// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.mau.fi/util/dbutil"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/crypto"
	"maunium.net/go/mautrix/crypto/backup"
	"maunium.net/go/mautrix/crypto/cryptohelper"
	"maunium.net/go/mautrix/crypto/ssss"
	"maunium.net/go/mautrix/crypto/verificationhelper"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

// CrossSigned is the trust bar for sharing a room key and for showing a
// decrypted message without an untrusted marker. Anything below cross-signed
// trust-on-first-use is withheld with m.unverified.
func CrossSigned(state id.TrustState) bool {
	return state >= id.TrustStateCrossSignedTOFU
}

func (c *Client) prepareCrypto(ctx context.Context, mx *mautrix.Client) {
	c.mu.Lock()
	on := c.encrypt
	c.mu.Unlock()
	if !on {
		return
	}
	if err := c.startCrypto(ctx, mx); err != nil {
		c.logInfo("encryption unavailable", "err", err)
	}
}

func (c *Client) startCrypto(ctx context.Context, mx *mautrix.Client) error {
	pickle, err := c.db.PickleKey()
	if err != nil {
		return err
	}
	store, err := openCryptoDB(c.db.CryptoPath())
	if err != nil {
		return err
	}
	helper, err := cryptohelper.NewCryptoHelper(mx, pickle, store)
	if err != nil {
		_ = store.Close()
		return err
	}
	helper.DBAccountID = mx.UserID.String()
	helper.DecryptErrorCallback = func(*event.Event, error) {}
	helper.CustomPostDecrypt = c.onDecrypted
	mx.Crypto = helper
	if err := helper.Init(ctx); err != nil {
		_ = helper.Close()
		mx.Crypto = nil
		return err
	}
	mach := helper.Machine()
	mach.SendKeysMinTrust = id.TrustStateCrossSignedTOFU
	verify := verificationhelper.NewVerificationHelper(mx, mach, nil, c, false, false, true)
	if err := verify.Init(ctx); err != nil {
		c.logInfo("verification", "err", err)
		verify = nil
	}
	c.mu.Lock()
	c.crypto = helper
	c.verify = verify
	c.mu.Unlock()
	return nil
}

func openCryptoDB(path string) (*dbutil.Database, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, err
	}
	raw, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(DELETE)")
	if err != nil {
		return nil, err
	}
	raw.SetMaxOpenConns(1)
	db, err := dbutil.NewWithDB(raw, "sqlite")
	if err != nil {
		_ = raw.Close()
		return nil, err
	}
	return db, nil
}

func (c *Client) closeCrypto() {
	c.mu.Lock()
	helper := c.crypto
	c.crypto = nil
	c.verify = nil
	c.sasTxn = ""
	c.sasLine = ""
	c.askTxn = ""
	c.mu.Unlock()
	if helper != nil {
		_ = helper.Close()
	}
}

func (c *Client) machine() *crypto.OlmMachine {
	c.mu.Lock()
	helper := c.crypto
	c.mu.Unlock()
	if helper == nil {
		return nil
	}
	return helper.Machine()
}

// HasCrypto reports that Megolm is loaded for this session.
func (c *Client) HasCrypto() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.crypto != nil
}

// HasSAS reports that an emoji or decimal SAS is waiting for a match.
func (c *Client) HasSAS() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sasTxn != ""
}

// HasVerificationRequest reports an incoming verification waiting to be accepted.
func (c *Client) HasVerificationRequest() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.askTxn != ""
}

// HasRecoveryKey reports that a recovery key is still on the status line.
func (c *Client) HasRecoveryKey() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.recovery != ""
}

// HideRecoveryKey drops the recovery key from the status line.
func (c *Client) HideRecoveryKey() {
	c.mu.Lock()
	c.recovery = ""
	c.mu.Unlock()
}

func (c *Client) dispatchSend(ctx context.Context, mx *mautrix.Client, roomID string, evtType event.Type, content any) (*mautrix.RespSendEvent, error) {
	c.mu.Lock()
	helper := c.crypto
	c.mu.Unlock()
	room, err := c.db.Room(roomID)
	if err != nil || !room.Encrypted {
		return mx.SendMessageEvent(ctx, id.RoomID(roomID), evtType, content)
	}
	if helper == nil {
		return nil, errors.New("this room is encrypted")
	}
	encrypted, err := helper.Encrypt(ctx, id.RoomID(roomID), evtType, content)
	if err != nil {
		return nil, err
	}
	return mx.SendMessageEvent(ctx, id.RoomID(roomID), event.EventEncrypted, encrypted)
}

func (c *Client) onDecrypted(_ context.Context, ev *event.Event) {
	if ev == nil {
		return
	}
	c.mu.Lock()
	self := c.userID
	c.mu.Unlock()
	c.storeDecrypted(ev, self, true)
	c.emit(UIEvent{Kind: EventSynced})
}

func (c *Client) storeDecrypted(ev *event.Event, self string, live bool) {
	markUntrusted(ev)
	switch ev.Type.Type {
	case event.EventReaction.Type:
		c.applyReaction(ev)
	default:
		c.storeMessage(ev, self, live)
	}
}

func markUntrusted(ev *event.Event) {
	if ev == nil || !ev.Mautrix.WasEncrypted || CrossSigned(ev.Mautrix.TrustState) {
		return
	}
	msg := ev.Content.AsMessage()
	if msg == nil || strings.HasPrefix(msg.Body, "untrusted ") {
		return
	}
	msg.Body = "untrusted " + msg.Body
}

func (c *Client) warnCrossSigning(ctx context.Context) {
	mach := c.machine()
	if mach == nil || mach.CryptoStore == nil || mach.Client == nil {
		return
	}
	keys, err := mach.CryptoStore.GetCrossSigningKeys(ctx, mach.Client.UserID)
	if err != nil || keys == nil {
		return
	}
	master := keys[id.XSUsageMaster]
	changed := master.Key != "" && master.First != "" && master.Key != master.First
	c.mu.Lock()
	c.keyChanged = changed
	c.mu.Unlock()
}

// SetupRecovery creates secret storage, publishes cross-signing keys, and
// starts a megolm backup. The account password is used only for interactive
// auth and is not stored. The returned recovery key is shown once.
func (c *Client) SetupRecovery(ctx context.Context, password string) (string, error) {
	mach := c.machine()
	if mach == nil {
		return "", errors.New("encryption is not ready")
	}
	c.mu.Lock()
	user := c.userID
	c.mu.Unlock()
	recovery, _, err := mach.GenerateAndUploadCrossSigningKeys(ctx, func(ui *mautrix.RespUserInteractive) any {
		return &mautrix.ReqUIAuthLogin{
			BaseAuthData: mautrix.BaseAuthData{
				Type:    mautrix.AuthTypePassword,
				Session: ui.Session,
			},
			User:     user,
			Password: password,
		}
	}, "")
	if recovery != "" {
		c.mu.Lock()
		c.recovery = recovery
		c.mu.Unlock()
	}
	if err != nil {
		return recovery, err
	}
	if err := mach.SignOwnDevice(ctx, mach.OwnIdentity()); err != nil {
		return recovery, err
	}
	if err := mach.SignOwnMasterKey(ctx); err != nil {
		return recovery, err
	}
	if berr := c.createBackup(ctx, mach, recovery); berr != nil {
		c.logInfo("key backup", "err", berr)
	}
	return recovery, nil
}

// UnlockRecovery loads cross-signing keys from secret storage and restores
// the megolm backup when one is stored there.
func (c *Client) UnlockRecovery(ctx context.Context, recovery string) error {
	mach := c.machine()
	if mach == nil {
		return errors.New("encryption is not ready")
	}
	if err := mach.VerifyWithRecoveryKey(ctx, strings.TrimSpace(recovery)); err != nil {
		return err
	}
	if err := c.restoreBackup(ctx, mach, strings.TrimSpace(recovery)); err != nil {
		c.logInfo("key backup", "err", err)
	}
	return nil
}

func (c *Client) createBackup(ctx context.Context, mach *crypto.OlmMachine, recovery string) error {
	key, err := recoveryKey(ctx, mach, recovery)
	if err != nil {
		return err
	}
	bk, err := backup.NewMegolmBackupKey()
	if err != nil {
		return err
	}
	if err := mach.SSSS.SetEncryptedAccountData(ctx, event.AccountDataMegolmBackupKey, bk.Bytes(), key); err != nil {
		return err
	}
	auth := backup.MegolmAuthData{
		PublicKey: id.Ed25519(base64.RawStdEncoding.EncodeToString(bk.PublicKey().Bytes())),
	}
	resp, err := mach.Client.CreateKeyBackupVersion(ctx, &mautrix.ReqRoomKeysVersionCreate[backup.MegolmAuthData]{
		Algorithm: id.KeyBackupAlgorithmMegolmBackupV1,
		AuthData:  auth,
	})
	if err != nil {
		return err
	}
	if err := mach.SetKeyBackupVersion(ctx, resp.Version); err != nil {
		return err
	}
	c.uploadBackup(ctx, mach, bk, resp.Version)
	return nil
}

func (c *Client) restoreBackup(ctx context.Context, mach *crypto.OlmMachine, recovery string) error {
	key, err := recoveryKey(ctx, mach, recovery)
	if err != nil {
		return err
	}
	raw, err := mach.SSSS.GetDecryptedAccountData(ctx, event.AccountDataMegolmBackupKey, key)
	if err != nil {
		return err
	}
	bk, err := backup.MegolmBackupKeyFromBytes(raw)
	if err != nil {
		return err
	}
	_, err = mach.DownloadAndStoreLatestKeyBackup(ctx, bk)
	return err
}

func recoveryKey(ctx context.Context, mach *crypto.OlmMachine, recovery string) (*ssss.Key, error) {
	keyID, keyData, err := mach.SSSS.GetDefaultKeyData(ctx)
	if err != nil {
		return nil, err
	}
	return keyData.VerifyRecoveryKey(keyID, recovery)
}

func (c *Client) uploadBackup(ctx context.Context, mach *crypto.OlmMachine, bk *backup.MegolmBackupKey, version id.KeyBackupVersion) {
	if mach.CryptoStore == nil || mach.Client == nil {
		return
	}
	sessions, err := mach.CryptoStore.GetGroupSessionsWithoutKeyBackupVersion(ctx, version).AsList()
	if err != nil {
		c.logInfo("key backup", "err", err)
		return
	}
	for _, sess := range sessions {
		if sess == nil || sess.Internal == nil {
			continue
		}
		exported, err := sess.Internal.Export(sess.Internal.FirstKnownIndex())
		if err != nil {
			continue
		}
		payload := backup.MegolmSessionData{
			Algorithm:          id.AlgorithmMegolmV1,
			ForwardingKeyChain: sess.ForwardingChains,
			SenderClaimedKeys:  backup.SenderClaimedKeys{Ed25519: sess.SigningKey},
			SenderKey:          id.SenderKey(sess.SenderKey),
			SessionKey:         string(exported),
			SharedHistory:      sess.SharedHistory,
		}
		enc, err := backup.EncryptSessionData(bk, payload)
		if err != nil {
			continue
		}
		raw, err := json.Marshal(enc)
		if err != nil {
			continue
		}
		_, err = mach.Client.PutKeysInBackupForRoomAndSession(ctx, version, sess.RoomID, sess.ID(), &mautrix.ReqKeyBackupData{
			FirstMessageIndex: int(sess.Internal.FirstKnownIndex()),
			ForwardedCount:    len(sess.ForwardingChains),
			SessionData:       raw,
		})
		if err != nil {
			c.logInfo("key backup", "err", err)
		}
	}
}

// StartVerification asks another user to compare SAS emoji.
func (c *Client) StartVerification(ctx context.Context, user string) error {
	c.mu.Lock()
	verify := c.verify
	c.mu.Unlock()
	if verify == nil {
		return errors.New("verification is not ready")
	}
	txn, err := verify.StartVerification(ctx, id.UserID(strings.TrimSpace(user)))
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.askTxn = txn.String()
	c.mu.Unlock()
	return nil
}

// AcceptVerification accepts the pending request and starts SAS when offered.
func (c *Client) AcceptVerification(ctx context.Context) error {
	c.mu.Lock()
	verify := c.verify
	txn := c.askTxn
	c.mu.Unlock()
	if verify == nil || txn == "" {
		return errors.New("no verification request")
	}
	return verify.AcceptVerification(ctx, id.VerificationTransactionID(txn))
}

// ConfirmSAS tells the other device that the emoji or decimals match.
func (c *Client) ConfirmSAS(ctx context.Context) error {
	c.mu.Lock()
	verify := c.verify
	txn := c.sasTxn
	c.mu.Unlock()
	if verify == nil || txn == "" {
		return errors.New("no SAS in progress")
	}
	if err := verify.ConfirmSAS(ctx, id.VerificationTransactionID(txn)); err != nil {
		return err
	}
	c.mu.Lock()
	c.sasTxn = ""
	c.sasLine = ""
	c.mu.Unlock()
	return nil
}

// RejectSAS cancels the SAS comparison.
func (c *Client) RejectSAS(ctx context.Context) error {
	c.mu.Lock()
	verify := c.verify
	txn := c.sasTxn
	if txn == "" {
		txn = c.askTxn
	}
	c.mu.Unlock()
	if verify == nil || txn == "" {
		return errors.New("no SAS in progress")
	}
	err := verify.CancelVerification(ctx, id.VerificationTransactionID(txn), event.VerificationCancelCodeUser, "SAS did not match")
	c.mu.Lock()
	c.sasTxn = ""
	c.sasLine = ""
	c.askTxn = ""
	c.mu.Unlock()
	return err
}

// VerificationRequested is called when another device asks to verify.
func (c *Client) VerificationRequested(_ context.Context, txnID id.VerificationTransactionID, from id.UserID, _ id.DeviceID) {
	c.mu.Lock()
	c.askTxn = txnID.String()
	c.mu.Unlock()
	c.emit(UIEvent{Kind: EventStatus, Text: "verification request from " + from.String()})
}

// VerificationReady starts SAS. QR is not offered. StartSAS takes the same
// lock the helper holds while it calls this, so it runs after this returns.
func (c *Client) VerificationReady(_ context.Context, txnID id.VerificationTransactionID, _ id.DeviceID, supportsSAS, _ bool, _ *verificationhelper.QRCode) {
	c.mu.Lock()
	verify := c.verify
	c.askTxn = txnID.String()
	c.mu.Unlock()
	if !supportsSAS || verify == nil {
		c.emit(UIEvent{Kind: EventStatus, Text: "the other device has no SAS verification"})
		return
	}
	go func() {
		if err := verify.StartSAS(c.root, txnID); err != nil {
			c.emit(UIEvent{Kind: EventError, Err: err})
		}
	}()
}

// VerificationCancelled clears a cancelled request.
func (c *Client) VerificationCancelled(_ context.Context, _ id.VerificationTransactionID, _ event.VerificationCancelCode, reason string) {
	c.mu.Lock()
	c.askTxn = ""
	c.sasTxn = ""
	c.sasLine = ""
	c.mu.Unlock()
	if reason == "" {
		reason = "verification cancelled"
	}
	c.emit(UIEvent{Kind: EventStatus, Text: reason})
}

// VerificationDone clears the SAS prompt.
func (c *Client) VerificationDone(_ context.Context, _ id.VerificationTransactionID, _ event.VerificationMethod) {
	c.mu.Lock()
	c.askTxn = ""
	c.sasTxn = ""
	c.sasLine = ""
	c.mu.Unlock()
	c.emit(UIEvent{Kind: EventStatus, Text: "device verified"})
}

// ShowSAS puts the emoji or decimal SAS on the status line.
func (c *Client) ShowSAS(_ context.Context, txnID id.VerificationTransactionID, emojis []rune, emojiDescriptions []string, decimals []int) {
	line := sasText(emojis, emojiDescriptions, decimals)
	c.mu.Lock()
	c.sasTxn = txnID.String()
	c.sasLine = line
	c.mu.Unlock()
	c.emit(UIEvent{Kind: EventStatus, Text: line})
}

func sasText(emojis []rune, descriptions []string, decimals []int) string {
	var b strings.Builder
	b.WriteString("SAS")
	for i, emoji := range emojis {
		b.WriteByte(' ')
		b.WriteRune(emoji)
		if i < len(descriptions) && descriptions[i] != "" {
			b.WriteByte(' ')
			b.WriteString(descriptions[i])
		}
	}
	if len(decimals) > 0 {
		b.WriteString(" ")
		for i, n := range decimals {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(strconv.Itoa(n))
		}
	}
	return b.String()
}

var _ verificationhelper.RequiredCallbacks = (*Client)(nil)
var _ verificationhelper.ShowSASCallbacks = (*Client)(nil)
