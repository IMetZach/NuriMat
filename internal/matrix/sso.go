// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// SSOURL is the homeserver redirect that returns to the local callback.
func SSOURL(homeserver, callback string) string {
	base := strings.TrimRight(strings.TrimSpace(homeserver), "/")
	return base + "/_matrix/client/v3/login/sso/redirect?redirectUrl=" + url.QueryEscape(callback)
}

// CheckSSO reports whether the homeserver advertises m.login.sso.
func (c *Client) CheckSSO(ctx context.Context, homeserver, userID string) (bool, error) {
	resolved, err := ResolveHomeserver(ctx, homeserver, userID)
	if err != nil {
		return false, err
	}
	mx, err := mautrix.NewClient(resolved, "", "")
	if err != nil {
		return false, err
	}
	flows, err := mx.GetLoginFlows(ctx)
	if err != nil {
		return false, err
	}
	on := flows != nil && flows.FirstFlowOfType(mautrix.AuthTypeSSO) != nil
	c.mu.Lock()
	c.sso = on
	c.ssoKnown = true
	c.mu.Unlock()
	return on, nil
}

// HasSSO reports the last login-flow check. It is false until CheckSSO runs.
func (c *Client) HasSSO() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sso
}

// SSOLogin holds the browser URL and a wait for the login token.
type SSOLogin struct {
	URL    string
	Opened bool
	Token  <-chan string
	Cancel func()
}

// BeginSSO listens on localhost and opens the homeserver SSO page.
func BeginSSO(ctx context.Context, homeserver string) (*SSOLogin, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	tcp, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		ln.Close()
		return nil, errors.New("sso listener")
	}
	callback := fmt.Sprintf("http://127.0.0.1:%d/callback", tcp.Port)
	link := SSOURL(homeserver, callback)
	tokens := make(chan string, 1)
	srv := &http.Server{}
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}
		token := r.URL.Query().Get("loginToken")
		if token != "" {
			select {
			case tokens <- token:
			default:
			}
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("nurimat login finished. You can close this tab.\n"))
		go srv.Close()
	})
	go srv.Serve(ln)
	browser := exec.Command("xdg-open", link)
	opened := browser.Start() == nil
	if opened {
		go browser.Wait()
	}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	return &SSOLogin{
		URL:    link,
		Opened: opened,
		Token:  tokens,
		Cancel: func() { srv.Close() },
	}, nil
}

// FinishSSO completes m.login.token and stores the access token.
func (c *Client) FinishSSO(ctx context.Context, homeserver, userID, loginToken string) error {
	if strings.TrimSpace(loginToken) == "" {
		return errors.New("missing login token")
	}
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
	req := &mautrix.ReqLogin{
		Type:                     mautrix.AuthTypeToken,
		Token:                    loginToken,
		InitialDeviceDisplayName: c.deviceName,
		StoreCredentials:         true,
		StoreHomeserverURL:       true,
	}
	resp, err := mx.Login(ctx, req)
	if err != nil {
		return err
	}
	return c.finishLogin(ctx, mx, userID, resolved, resp)
}

func (c *Client) finishLogin(ctx context.Context, mx *mautrix.Client, userID, resolved string, resp *mautrix.RespLogin) error {
	if mx.HomeserverURL != nil && mx.HomeserverURL.String() != "" {
		resolved = strings.TrimRight(mx.HomeserverURL.String(), "/")
	}
	user := userID
	if resp.UserID != "" {
		user = resp.UserID.String()
	}
	device := resp.DeviceID.String()
	if err := c.db.SaveLogin(storage.Session{
		Homeserver:  resolved,
		UserID:      user,
		DeviceID:    device,
		AccessToken: resp.AccessToken,
	}); err != nil {
		return err
	}
	c.bind(mx, user)
	c.prepareCrypto(ctx, mx)
	c.armSync(mx)
	c.emit(UIEvent{Kind: EventStatus, Text: c.StatusLine()})
	c.logInfo("logged in", "user", user, "device", device, "homeserver", resolved)
	return nil
}
