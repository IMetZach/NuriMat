// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/crypto/cryptohelper"
	"maunium.net/go/mautrix/crypto/verificationhelper"
	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// ErrNeedLogin means there is no usable access token.
var ErrNeedLogin = errors.New("login required")

// EventKind is a UI notification from the sync loop.
type EventKind int

const (
	// EventSynced means the local database changed.
	EventSynced EventKind = iota
	// EventStatus is a status-bar string.
	EventStatus
	// EventError is a failure to show in the status bar.
	EventError
	// EventUpgraded means the open room was replaced and the new room is in Text.
	EventUpgraded
)

// UIEvent is delivered to the Bubble Tea model.
type UIEvent struct {
	Kind EventKind
	Text string
	Err  error
}

// Client speaks the Matrix Client-Server API for one account.
type Client struct {
	mu             sync.Mutex
	db             *storage.DB
	log            *slog.Logger
	deviceName     string
	root           context.Context
	stop           context.CancelFunc
	syncCancel     context.CancelFunc
	mx             *mautrix.Client
	userID         string
	typingUsers    map[string][]string
	events         chan UIEvent
	encrypt        bool
	urlGrabDefault bool
	grabDir        string
	messageDir     string
	cacheDir       string
	crypto         *cryptohelper.CryptoHelper
	verify         *verificationhelper.VerificationHelper
	sasTxn         string
	sasLine        string
	askTxn         string
	recovery       string
	keyChanged     bool
	sso            bool
	ssoKnown       bool
}

// New builds a client. It does not connect.
func New(db *storage.DB, log *slog.Logger, deviceName string) *Client {
	if deviceName == "" {
		deviceName = "nurimat"
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		db:         db,
		log:        log,
		deviceName: deviceName,
		root:       ctx,
		stop:       cancel,
		events:     make(chan UIEvent, 32),
		encrypt:    true,
	}
}

// UseEncryption turns Megolm on or off before login. The default is on.
func (c *Client) UseEncryption(on bool) {
	c.mu.Lock()
	c.encrypt = on
	c.mu.Unlock()
}

// UseCacheDir sets the media cache directory. Empty keeps the XDG cache.
func (c *Client) UseCacheDir(dir string) {
	c.mu.Lock()
	c.cacheDir = dir
	c.mu.Unlock()
}

// Syncing reports whether a sync loop is running.
func (c *Client) Syncing() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.syncCancel != nil
}

// Session returns the stored login, if any.
func (c *Client) Session() (storage.Session, error) { return c.db.Session() }

// Events is the stream the UI waits on.
func (c *Client) Events() <-chan UIEvent { return c.events }

// Context is cancelled by Stop.
func (c *Client) Context() context.Context { return c.root }

// DB is the state database.
func (c *Client) DB() *storage.DB { return c.db }

// Stop ends sync and in-flight requests.
func (c *Client) Stop() {
	c.stopSync()
	c.closeCrypto()
	if c.stop != nil {
		c.stop()
	}
}

// UserID is the logged-in account, if one is set.
func (c *Client) UserID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.userID
}
func (c *Client) HasToken() bool {
	sess, err := c.db.Session()
	return err == nil && sess.AccessToken != ""
}

// StatusLine is the logged-in identity, or "not connected".
func (c *Client) StatusLine() string {
	c.mu.Lock()
	sas := c.sasLine
	recovery := c.recovery
	changed := c.keyChanged
	c.mu.Unlock()
	sess, err := c.db.Session()
	if err != nil || sess.AccessToken == "" || sess.UserID == "" {
		return "not connected"
	}
	line := sess.UserID
	if sess.DeviceID != "" {
		line += " · " + sess.DeviceID
	}
	if changed {
		line += " · cross-signing key changed"
	}
	if sas != "" {
		line += " · " + sas
	}
	if recovery != "" {
		line += " · recovery key " + recovery
	}
	return line
}

// Rooms returns every stored room.
func (c *Client) Rooms() ([]storage.Room, error) { return c.db.ListRooms() }

// Messages returns the stored timeline for a room.
func (c *Client) Messages(roomID string) ([]storage.Message, error) {
	return c.db.ListMessages(roomID)
}

// Members returns joined members of a room.
func (c *Client) Members(roomID string) ([]storage.Member, error) {
	return c.db.ListJoined(roomID)
}

// ResolveHomeserver finds the client API base URL. A full URL is used as given
// when discovery does not answer. A bare name, or the domain of userID, is
// resolved with .well-known/matrix/client and otherwise https://name.
func ResolveHomeserver(ctx context.Context, configured, userID string) (string, error) {
	configured = strings.TrimSpace(configured)
	if configured != "" && strings.Contains(configured, "://") {
		u, err := url.Parse(configured)
		if err != nil || u.Host == "" {
			return "", fmt.Errorf("homeserver: %w", err)
		}
		if wk, err := mautrix.DiscoverClientAPI(ctx, u.Host); err == nil && wk != nil && wk.Homeserver.BaseURL != "" {
			return strings.TrimRight(wk.Homeserver.BaseURL, "/"), nil
		}
		return strings.TrimRight(configured, "/"), nil
	}
	name := configured
	if name == "" {
		_, server, err := id.UserID(userID).Parse()
		if err != nil || server == "" {
			return "", errors.New("homeserver required")
		}
		name = server
	}
	if wk, err := mautrix.DiscoverClientAPI(ctx, name); err == nil && wk != nil && wk.Homeserver.BaseURL != "" {
		return strings.TrimRight(wk.Homeserver.BaseURL, "/"), nil
	}
	return "https://" + name, nil
}

// Resume continues a stored session. An unknown token clears it and returns ErrNeedLogin.
func (c *Client) Resume(ctx context.Context, configuredHS, configuredUser string) error {
	c.closeCrypto()
	sess, err := c.db.Session()
	if err != nil {
		return err
	}
	if sess.AccessToken == "" {
		return ErrNeedLogin
	}
	user := sess.UserID
	if user == "" {
		user = configuredUser
	}
	base := sess.Homeserver
	if base == "" {
		base = configuredHS
	}
	resolved, err := ResolveHomeserver(ctx, base, user)
	if err != nil {
		return err
	}
	mx, err := mautrix.NewClient(resolved, id.UserID(user), sess.AccessToken)
	if err != nil {
		return err
	}
	mx.DeviceID = id.DeviceID(sess.DeviceID)
	mx.Store = tokenStore{db: c.db}
	if _, err := mx.Versions(ctx); err != nil {
		return fmt.Errorf("versions: %w", err)
	}
	who, err := mx.Whoami(ctx)
	if err != nil {
		if errors.Is(err, mautrix.MUnknownToken) {
			_ = c.db.ClearToken()
			return ErrNeedLogin
		}
		return err
	}
	if who.UserID != "" {
		user = who.UserID.String()
	}
	device := sess.DeviceID
	if who.DeviceID != "" {
		device = who.DeviceID.String()
	}
	mx.DeviceID = id.DeviceID(device)
	if err := c.db.SaveLogin(storage.Session{
		Homeserver:  resolved,
		UserID:      user,
		DeviceID:    device,
		AccessToken: sess.AccessToken,
	}); err != nil {
		return err
	}
	c.bind(mx, user)
	c.prepareCrypto(ctx, mx)
	c.armSync(mx)
	c.emit(UIEvent{Kind: EventStatus, Text: c.StatusLine()})
	c.logInfo("resumed", "user", user, "device", device, "homeserver", resolved)
	return nil
}

// Login performs password login and starts sync. The password is not stored.
func (c *Client) Login(ctx context.Context, homeserver, userID, password string) error {
	c.stopSync()
	c.closeCrypto()
	resolved, err := ResolveHomeserver(ctx, homeserver, userID)
	if err != nil {
		return err
	}
	mx, err := mautrix.NewClient(resolved, id.UserID(userID), "")
	if err != nil {
		return err
	}
	mx.Store = tokenStore{db: c.db}
	if _, err := mx.Versions(ctx); err != nil {
		return fmt.Errorf("versions: %w", err)
	}
	sess, _ := c.db.Session()
	req := &mautrix.ReqLogin{
		Type:                     mautrix.AuthTypePassword,
		Identifier:               mautrix.UserIdentifier{Type: mautrix.IdentifierTypeUser, User: userID},
		Password:                 password,
		InitialDeviceDisplayName: c.deviceName,
		StoreCredentials:         true,
		StoreHomeserverURL:       true,
	}
	if sess.DeviceID != "" && (sess.UserID == "" || sess.UserID == userID) {
		req.DeviceID = id.DeviceID(sess.DeviceID)
	}
	resp, err := mx.Login(ctx, req)
	if err != nil {
		return err
	}
	return c.finishLogin(ctx, mx, userID, resolved, resp)
}

// Join joins a room id or alias and ensures a local row.
func (c *Client) Join(ctx context.Context, roomIDOrAlias string) (string, error) {
	roomIDOrAlias = strings.TrimSpace(roomIDOrAlias)
	if roomIDOrAlias == "" {
		return "", errors.New("room id required")
	}
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return "", errors.New("not connected")
	}
	resp, err := mx.JoinRoom(ctx, roomIDOrAlias, nil)
	if err != nil {
		return "", err
	}
	if err := c.db.EnsureRoom(resp.RoomID.String()); err != nil {
		return "", err
	}
	c.emit(UIEvent{Kind: EventSynced})
	return resp.RoomID.String(), nil
}

func (c *Client) bind(mx *mautrix.Client, user string) {
	c.mu.Lock()
	c.mx = mx
	c.userID = user
	c.mu.Unlock()
}

func (c *Client) armSync(mx *mautrix.Client) {
	if syncer, ok := mx.Syncer.(*mautrix.DefaultSyncer); ok {
		syncer.FilterJSON = timelineFilter()
		syncer.OnSync(c.onSync)
	}
	ctx, cancel := context.WithCancel(c.root)
	c.mu.Lock()
	c.syncCancel = cancel
	c.mu.Unlock()
	go func() {
		err := mx.SyncWithContext(ctx)
		if err == nil || errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, mautrix.MUnknownToken) {
			_ = c.db.ClearToken()
			c.emit(UIEvent{Kind: EventError, Err: ErrNeedLogin})
			return
		}
		c.logInfo("sync stopped", "err", err)
		c.emit(UIEvent{Kind: EventError, Err: err})
	}()
}

func (c *Client) stopSync() {
	c.mu.Lock()
	cancel := c.syncCancel
	mx := c.mx
	c.syncCancel = nil
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if mx != nil {
		mx.StopSync()
	}
}

func (c *Client) emit(ev UIEvent) {
	select {
	case c.events <- ev:
	default:
	}
}

func (c *Client) logInfo(msg string, args ...any) {
	if c.log != nil {
		c.log.Info(msg, args...)
	}
}
