package twitch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	// clientID identifies Chatveil as a public client. It is not a secret.
	clientID       = "e1tdfsiutfnlfpzas6jodte7db1lqj"
	oauthURL       = "https://id.twitch.tv/oauth2"
	oauthScope     = "moderator:read:chatters moderation:read channel:read:vips moderator:manage:chat_messages moderator:manage:banned_users user:write:chat"
	keyringService = "chatveil"
	keyringUser    = "twitch"
)

type token struct {
	ClientID string    `json:"clientId"`
	Scope    string    `json:"scope"`
	Access   string    `json:"access"`
	Refresh  string    `json:"refresh"`
	Expiry   time.Time `json:"expiry"`
	Login    string    `json:"login"`
	UserID   string    `json:"userId"`
}

// Auth handles the optional Twitch login (device code flow). The token is kept
// in the Windows Credential Manager.
type Auth struct {
	mu     sync.Mutex
	tok    *token
	cancel context.CancelFunc // stops a login in progress
}

// NewAuth restores the last login, unless the client ID or the permissions that
// Chatveil needs have changed since.
func NewAuth() *Auth {
	a := &Auth{}
	raw, err := keyring.Get(keyringService, keyringUser)
	var t token
	if err == nil && json.Unmarshal([]byte(raw), &t) == nil && t.ClientID == clientID && t.Scope == oauthScope {
		a.tok = &t
	}
	return a
}

func (a *Auth) Login() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.tok == nil {
		return ""
	}
	return a.tok.Login
}

func (a *Auth) store(t token) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	if err := keyring.Set(keyringService, keyringUser, string(raw)); err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	a.tok = &t
	return nil
}

type tokenResponse struct {
	Access    string `json:"access_token"`
	Refresh   string `json:"refresh_token"`
	ExpiresIn int    `json:"expires_in"`
	Message   string `json:"message"`
}

func oauthPost(ctx context.Context, path string, form url.Values, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, oauthURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, json.NewDecoder(resp.Body).Decode(out)
}

type DeviceCode struct {
	UserCode string `json:"user_code"`
	URL      string `json:"verification_uri"`
	device   string
	expires  time.Time
	interval time.Duration
}

// Begin gets the code that the user has to enter.
func (a *Auth) Begin() (DeviceCode, error) {
	var out struct {
		DeviceCode
		Device    string `json:"device_code"`
		ExpiresIn int    `json:"expires_in"`
		Interval  int    `json:"interval"`
		Message   string `json:"message"`
	}
	status, err := oauthPost(context.Background(), "/device", url.Values{"client_id": {clientID}, "scopes": {oauthScope}}, &out)
	if err != nil {
		return DeviceCode{}, explain(err)
	}
	if status != http.StatusOK {
		return DeviceCode{}, Error{"rejected", out.Message}
	}
	dc := out.DeviceCode
	dc.device = out.Device
	dc.expires = time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	dc.interval = time.Duration(max(out.Interval, 5)) * time.Second
	return dc, nil
}

// Wait blocks until the user has approved the login in the browser. Another call
// cancels the previous one.
func (a *Auth) Wait(dc DeviceCode) error {
	ctx, cancel := context.WithDeadline(context.Background(), dc.expires)
	defer cancel()
	a.mu.Lock()
	if a.cancel != nil {
		a.cancel()
	}
	a.cancel = cancel
	a.mu.Unlock()

	form := url.Values{
		"client_id": {clientID}, "scopes": {oauthScope}, "device_code": {dc.device},
		"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"},
	}
	for {
		select {
		case <-ctx.Done():
			return expired(ctx)
		case <-time.After(dc.interval):
		}
		var tr tokenResponse
		if _, err := oauthPost(ctx, "/token", form, &tr); err != nil {
			if ctx.Err() != nil {
				return expired(ctx)
			}
			continue
		}
		if tr.Access != "" {
			t := token{ClientID: clientID, Scope: oauthScope, Access: tr.Access, Refresh: tr.Refresh,
				Expiry: time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)}
			if err := identify(ctx, &t); err != nil {
				return explain(err)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			return a.store(t)
		}
		switch tr.Message {
		case "authorization_pending":
		case "slow_down":
			dc.interval += 5 * time.Second
		default:
			return Error{"rejected", tr.Message}
		}
	}
}

// expired tells a code that ran out from a login that was canceled.
func expired(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Error{Code: "codeExpired"}
	}
	return ctx.Err()
}

func identify(ctx context.Context, t *token) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, oauthURL+"/validate", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "OAuth "+t.Access)
	var out struct {
		Login  string `json:"login"`
		UserID string `json:"user_id"`
	}
	if err := doJSON(req, &out); err != nil {
		return err
	}
	t.Login, t.UserID = out.Login, out.UserID
	return nil
}

// client returns a ready Helix client and renews the token if necessary.
func (a *Auth) client(ctx context.Context) (helix, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.tok == nil {
		return helix{}, ErrLoggedOut
	}
	if time.Until(a.tok.Expiry) < 5*time.Minute {
		var tr tokenResponse
		status, err := oauthPost(ctx, "/token", url.Values{
			"client_id": {a.tok.ClientID}, "grant_type": {"refresh_token"}, "refresh_token": {a.tok.Refresh},
		}, &tr)
		if err != nil {
			return helix{}, err
		}
		if status == http.StatusBadRequest || status == http.StatusUnauthorized {
			a.clear()
			return helix{}, ErrLoggedOut
		}
		if tr.Access == "" {
			return helix{}, fmt.Errorf("refresh token: HTTP %d", status)
		}
		t := *a.tok
		t.Access, t.Refresh = tr.Access, tr.Refresh
		t.Expiry = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
		if err := a.store(t); err != nil {
			return helix{}, err
		}
	}
	return helix{a.tok.ClientID, a.tok.Access, a.tok.UserID}, nil
}

// invalidate forgets the login if err is a 401, for example because the user has
// disconnected Chatveil on Twitch.
func (a *Auth) invalidate(err error) {
	if hasStatus(err, http.StatusUnauthorized) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.clear()
	}
}

func (a *Auth) clear() {
	_ = keyring.Delete(keyringService, keyringUser)
	a.tok = nil
}

func (a *Auth) Logout() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
	if t := a.tok; t != nil {
		go func() {
			var ignored any
			_, _ = oauthPost(context.Background(), "/revoke", url.Values{"client_id": {t.ClientID}, "token": {t.Access}}, &ignored)
		}()
	}
	a.clear()
}
