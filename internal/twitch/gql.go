package twitch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// Without a login, channel info comes from the GraphQL API that the Twitch
// website uses; badges always do. It is undocumented and may change at any
// time. With a login, channel info comes from the official Helix API instead.
const (
	gqlURL      = "https://gql.twitch.tv/gql"
	gqlClientID = "kimne78kx3ncx6brgo4mv6wki5h1ko"
)

func gql(ctx context.Context, query string, vars map[string]any, out any) error {
	body, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gqlURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Client-Id", gqlClientID)
	req.Header.Set("Content-Type", "application/json")
	envelope := struct {
		Data any `json:"data"`
	}{out}
	return doJSON(req, &envelope)
}

func gqlRooms(ctx context.Context, ids []string) ([]RoomInfo, error) {
	var out struct {
		Users []*struct {
			ID, Login, DisplayName, ProfileImageURL string
			Stream                                  *struct {
				Title, CreatedAt string
				ViewersCount     int
				Game             *struct{ DisplayName string }
			}
		}
	}
	err := gql(ctx, `query($ids:[ID!]){users(ids:$ids){id login displayName profileImageURL(width:28) stream{title viewersCount createdAt game{displayName}}}}`,
		map[string]any{"ids": ids}, &out)
	if err != nil {
		return nil, err
	}
	var rooms []RoomInfo
	for _, u := range out.Users {
		if u == nil {
			continue
		}
		r := RoomInfo{ID: u.ID, Login: u.Login, Name: u.DisplayName, Avatar: u.ProfileImageURL}
		if s := u.Stream; s != nil {
			r.Live, r.Title, r.Viewers, r.StartedAt = true, s.Title, s.ViewersCount, s.CreatedAt
			if s.Game != nil {
				r.Game = s.Game.DisplayName
			}
		}
		rooms = append(rooms, r)
	}
	if len(rooms) == 0 {
		return nil, errors.New("gql returned no users")
	}
	return rooms, nil
}

// gqlSharedRooms returns every channel in the Shared Chat, or none if there is
// no session.
func gqlSharedRooms(ctx context.Context, roomID string) ([]string, error) {
	var out struct {
		SharedChatSession *struct {
			Participants []struct {
				Status  string
				Channel *struct{ ID string }
			}
		}
	}
	if err := gql(ctx, `query($id:ID!){sharedChatSession(channelID:$id){participants{status channel{id}}}}`, map[string]any{"id": roomID}, &out); err != nil {
		return nil, err
	}
	var ids []string
	if s := out.SharedChatSession; s != nil {
		for _, p := range s.Participants {
			if p.Status == "ACTIVE" && p.Channel != nil {
				ids = append(ids, p.Channel.ID)
			}
		}
	}
	return ids, nil
}

type gqlBadge struct{ SetID, Version, ImageURL string }

func loadBadges(ctx context.Context, room string) (map[string]string, error) {
	var out struct {
		Badges []gqlBadge
		User   *struct{ BroadcastBadges []gqlBadge }
	}
	var err error
	if room == "" {
		err = gql(ctx, `{badges{setID version imageURL(size:NORMAL)}}`, nil, &out)
	} else {
		err = gql(ctx, `query($id:ID!){user(id:$id){broadcastBadges{setID version imageURL(size:NORMAL)}}}`, map[string]any{"id": room}, &out)
	}
	if err != nil {
		return nil, err
	}
	list := out.Badges
	if out.User != nil {
		list = out.User.BroadcastBadges
	}
	m := make(map[string]string, len(list))
	for _, b := range list {
		m[b.SetID+"/"+b.Version] = b.ImageURL
	}
	return m, nil
}
