package twitch

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

var helixURL = "https://api.twitch.tv/helix" // replaced in tests

// helix calls the official API with the user's token.
type helix struct{ clientID, token, userID string }

func (h helix) do(ctx context.Context, method, path string, q url.Values, body, out any) error {
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, helixURL+path+"?"+q.Encode(), payload)
	if err != nil {
		return err
	}
	req.Header.Set("Client-Id", h.clientID)
	req.Header.Set("Authorization", "Bearer "+h.token)
	req.Header.Set("Content-Type", "application/json")
	return doJSON(req, out)
}

func (h helix) get(ctx context.Context, path string, q url.Values, out any) error {
	return h.do(ctx, http.MethodGet, path, q, nil, out)
}

func (h helix) rooms(ctx context.Context, ids []string) ([]RoomInfo, error) {
	var users struct {
		Data []struct {
			ID     string `json:"id"`
			Login  string `json:"login"`
			Name   string `json:"display_name"`
			Avatar string `json:"profile_image_url"`
		}
	}
	if err := h.get(ctx, "/users", url.Values{"id": ids}, &users); err != nil {
		return nil, err
	}
	var streams struct {
		Data []struct {
			UserID    string `json:"user_id"`
			Title     string `json:"title"`
			Game      string `json:"game_name"`
			Viewers   int    `json:"viewer_count"`
			StartedAt string `json:"started_at"`
		}
	}
	if err := h.get(ctx, "/streams", url.Values{"user_id": ids}, &streams); err != nil {
		return nil, err
	}
	rooms := make([]RoomInfo, 0, len(users.Data))
	for _, u := range users.Data {
		r := RoomInfo{ID: u.ID, Login: u.Login, Name: u.Name, Avatar: strings.Replace(u.Avatar, "300x300", "28x28", 1)}
		for _, s := range streams.Data {
			if s.UserID == u.ID {
				r.Live, r.Title, r.Game, r.Viewers, r.StartedAt = true, s.Title, s.Game, s.Viewers, s.StartedAt
			}
		}
		rooms = append(rooms, r)
	}
	return rooms, nil
}

// sharedRooms returns every channel in the Shared Chat, or none if there is no
// session.
func (h helix) sharedRooms(ctx context.Context, roomID string) ([]string, error) {
	var out struct {
		Data []struct {
			Participants []struct {
				ID string `json:"broadcaster_id"`
			} `json:"participants"`
		}
	}
	if err := h.get(ctx, "/shared_chat/session", url.Values{"broadcaster_id": {roomID}}, &out); err != nil {
		return nil, err
	}
	var ids []string
	for _, s := range out.Data {
		for _, p := range s.Participants {
			ids = append(ids, p.ID)
		}
	}
	return ids, nil
}

// users collects a paginated list of accounts, along with the total that
// Twitch reports (only some lists have one).
func (h helix) users(ctx context.Context, path string, q url.Values, maxPages int) (all []Viewer, total int, err error) {
	for range maxPages {
		var page struct {
			Data []struct {
				Login string `json:"user_login"`
				Name  string `json:"user_name"`
			}
			Total      int
			Pagination struct{ Cursor string }
		}
		if err := h.get(ctx, path, q, &page); err != nil {
			return nil, 0, err
		}
		total = page.Total
		for _, u := range page.Data {
			all = append(all, Viewer{Login: u.Login, Name: u.Name})
		}
		if page.Pagination.Cursor == "" {
			break
		}
		q.Set("after", page.Pagination.Cursor)
	}
	return all, total, nil
}

// chatters lists up to 10,000 people. Only the broadcaster and moderators may
// ask for it.
func (h helix) chatters(ctx context.Context, roomID string) ([]Viewer, int, error) {
	q := url.Values{"broadcaster_id": {roomID}, "moderator_id": {h.userID}, "first": {"1000"}}
	return h.users(ctx, "/chat/chatters", q, 10)
}

// roles maps the logins of moderators and VIPs to their role. Twitch only
// tells broadcasters about their own channel.
func (h helix) roles(ctx context.Context) (map[string]string, error) {
	roles := map[string]string{}
	for _, list := range []struct{ path, role string }{{"/channels/vips", "vip"}, {"/moderation/moderators", "moderator"}} {
		users, _, err := h.users(ctx, list.path, url.Values{"broadcaster_id": {h.userID}, "first": {"100"}}, 20)
		if err != nil {
			return nil, err
		}
		for _, u := range users {
			roles[u.Login] = list.role
		}
	}
	return roles, nil
}
