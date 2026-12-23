package twitch

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"time"
)

const (
	infoInterval  = time.Minute
	partnerExpiry = 15 * time.Minute // without a participant list, drop channels that are silent for this long
	partnerGrace  = 30 * time.Second // the list can lag behind the messages
)

// RoomInfo describes a channel and its stream.
type RoomInfo struct {
	ID        string `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	Main      bool   `json:"main"`
	Role      string `json:"role,omitempty"` // the user's role: broadcaster | moderator; only set on Main
	Live      bool   `json:"live"`
	Title     string `json:"title"`
	Game      string `json:"game"`
	Viewers   int    `json:"viewers"`
	StartedAt string `json:"startedAt"`
}

// RefreshInfo updates the stream info and the user's role right away.
func (s *Session) RefreshInfo() {
	select {
	case s.refresh <- struct{}{}:
	default:
	}
}

// runInfo updates the stream info every minute, and whenever RefreshInfo asks.
func (s *Session) runInfo(ctx context.Context) {
	tick := time.NewTicker(infoInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.refresh:
		}
		if err := s.updateInfo(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("stream info update failed", "error", err)
		}
	}
}

func (s *Session) updateInfo(ctx context.Context) error {
	room := s.room()
	if room == "" {
		return nil
	}
	api, err := s.auth.client(ctx)
	loggedIn := err == nil

	role := ""
	var active []string
	if loggedIn {
		role = s.role(ctx, api, room)
		active, err = api.sharedRooms(ctx, room)
		s.auth.invalidate(err)
	}
	if err != nil {
		active, err = gqlSharedRooms(ctx, room)
	}
	ids := append([]string{room}, s.updatePartners(room, active, err == nil)...)

	var rooms []RoomInfo
	if loggedIn {
		rooms, err = api.rooms(ctx, ids)
	}
	if !loggedIn || err != nil {
		rooms, err = gqlRooms(ctx, ids)
	}
	if err != nil {
		return err
	}
	for i := range rooms {
		if rooms[i].ID == room {
			rooms[i].Main, rooms[i].Role = true, role
		}
	}
	slices.SortStableFunc(rooms, func(a, b RoomInfo) int { return slices.Index(ids, a.ID) - slices.Index(ids, b.ID) })

	s.mu.Lock()
	s.rooms = rooms
	s.mu.Unlock()
	if ctx.Err() == nil {
		s.on.Rooms(rooms)
	}
	return nil
}

func (s *Session) Rooms() []RoomInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rooms
}

// role tells whether the user may moderate this channel. Only the broadcaster
// and moderators can read the chatter list, so trying that saves asking for one
// more permission. The answer is remembered.
func (s *Session) role(ctx context.Context, api helix, room string) string {
	if api.userID == room {
		return "broadcaster"
	}
	s.mu.Lock()
	isMod, notMod := s.modFor == api.userID, s.notModFor == api.userID
	s.mu.Unlock()
	if !isMod && !notMod {
		_, _, err := api.users(ctx, "/chat/chatters", url.Values{"broadcaster_id": {room}, "moderator_id": {api.userID}, "first": {"1"}}, 1)
		s.mu.Lock()
		if err == nil {
			s.modFor, isMod = api.userID, true
		} else if hasStatus(err, http.StatusForbidden) {
			s.notModFor = api.userID
		}
		s.mu.Unlock()
		s.auth.invalidate(err)
	}
	if isMod {
		return "moderator"
	}
	return ""
}

// updatePartners updates and returns the other channels of the Shared Chat.
// known means that active is the complete list from Twitch. Otherwise, recent
// messages are the only clue.
func (s *Session) updatePartners(main string, active []string, known bool) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for _, id := range active {
		if id != main {
			s.partners[id] = now
		}
	}
	expiry := partnerExpiry
	if known {
		expiry = partnerGrace
	}
	var ids []string
	for id, seen := range s.partners {
		if now.Sub(seen) > expiry {
			delete(s.partners, id)
			continue
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
