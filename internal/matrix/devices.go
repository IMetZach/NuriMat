// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"
	"os"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/id"
)

// ErrNeedAuth means the homeserver wants the account password for this request.
var ErrNeedAuth = errors.New("account password required")

// Session is one homeserver device, not a cross-signing trust entry.
type Session struct {
	ID      string
	Name    string
	Current bool
}

// Devices lists the account's sessions.
func (c *Client) Devices(ctx context.Context) ([]Session, error) {
	c.mu.Lock()
	mx := c.mx
	self := ""
	c.mu.Unlock()
	if mx == nil {
		return nil, errors.New("not connected")
	}
	sess, _ := c.db.Session()
	self = sess.DeviceID
	resp, err := mx.GetDevicesInfo(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Session, 0, len(resp.Devices))
	for _, device := range resp.Devices {
		name := device.DisplayName
		if name == "" {
			name = device.DeviceID.String()
		}
		out = append(out, Session{
			ID:      device.DeviceID.String(),
			Name:    name,
			Current: device.DeviceID.String() == self,
		})
	}
	return out, nil
}

// RenameDevice sets a session display name. An empty password is tried first.
func (c *Client) RenameDevice(ctx context.Context, deviceID, name, password string) error {
	c.mu.Lock()
	mx := c.mx
	user := c.userID
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	req := map[string]any{"display_name": name}
	if password != "" {
		req["auth"] = passwordAuth(user, password, "")
	}
	_, err := mx.MakeRequest(ctx, "PUT", mx.BuildClientURL("v3", "devices", deviceID), req, nil)
	session, needsAuth := authChallenge(err)
	if err != nil && needsAuth && password == "" {
		return ErrNeedAuth
	}
	if err != nil && needsAuth && password != "" {
		req["auth"] = passwordAuth(user, password, session)
		_, err = mx.MakeRequest(ctx, "PUT", mx.BuildClientURL("v3", "devices", deviceID), req, nil)
	}
	return err
}

// DeleteDevice removes a session. Deleting the current session logs this client out.
func (c *Client) DeleteDevice(ctx context.Context, deviceID, password string) error {
	c.mu.Lock()
	mx := c.mx
	user := c.userID
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	sess, _ := c.db.Session()
	req := &mautrix.ReqDeleteDevice[any]{}
	if password != "" {
		req.Auth = passwordAuth(user, password, "")
	}
	err := mx.DeleteDevice(ctx, id.DeviceID(deviceID), req)
	session, needsAuth := authChallenge(err)
	if err != nil && needsAuth && password == "" {
		return ErrNeedAuth
	}
	if err != nil && needsAuth && password != "" {
		req.Auth = passwordAuth(user, password, session)
		err = mx.DeleteDevice(ctx, id.DeviceID(deviceID), req)
	}
	if err != nil {
		return err
	}
	if deviceID == sess.DeviceID {
		c.stopSync()
		c.closeCrypto()
		_ = os.Remove(c.db.CryptoPath())
		_ = c.db.ClearToken()
		return ErrNeedLogin
	}
	return nil
}

func passwordAuth(user, password, session string) *mautrix.ReqUIAuthLogin {
	return &mautrix.ReqUIAuthLogin{
		BaseAuthData: mautrix.BaseAuthData{
			Type:    mautrix.AuthTypePassword,
			Session: session,
		},
		User:     user,
		Password: password,
	}
}

func authChallenge(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	var resp mautrix.RespError
	if !errors.As(err, &resp) {
		var ptr *mautrix.RespError
		if !errors.As(err, &ptr) || ptr == nil {
			return "", false
		}
		resp = *ptr
	}
	if resp.StatusCode != 401 && resp.ErrCode != "M_FORBIDDEN" {
		return "", false
	}
	session, _ := resp.ExtraData["session"].(string)
	return session, true
}
