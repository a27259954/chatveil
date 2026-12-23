package twitch

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// Every action targets the connected channel (broadcaster_id) and the message
// ID received there. In a Shared Chat, Twitch decides how far it reaches:
// deleting a message from another channel only hides it here, and timeouts and
// bans of that channel's viewers end with the session.

func (s *Session) act(ctx context.Context, f func(api helix, room string) error) error {
	room := s.room()
	if room == "" {
		return ErrNotConnected
	}
	api, err := s.auth.client(ctx)
	if err == nil {
		err = f(api, room)
		s.auth.invalidate(err)
	}
	return explain(err)
}

func (s *Session) DeleteMessage(ctx context.Context, id string) error {
	if id == "" {
		return Error{Code: "cannotDelete"} // without an ID, Twitch would clear the whole chat
	}
	return s.act(ctx, func(api helix, room string) error {
		q := url.Values{"broadcaster_id": {room}, "moderator_id": {api.userID}, "message_id": {id}}
		err := api.do(ctx, http.MethodDelete, "/moderation/chat", q, nil, nil)
		if hasStatus(err, http.StatusNotFound) {
			return Error{Code: "messageGone"}
		}
		return err
	})
}

// Ban times a user out for the given number of seconds, or for good if it is 0.
func (s *Session) Ban(ctx context.Context, userID string, seconds int) error {
	return s.act(ctx, func(api helix, room string) error {
		data := map[string]any{"user_id": userID}
		if seconds > 0 {
			data["duration"] = seconds
		}
		q := url.Values{"broadcaster_id": {room}, "moderator_id": {api.userID}}
		return api.do(ctx, http.MethodPost, "/moderation/bans", q, map[string]any{"data": data}, nil)
	})
}

// Unban lifts both timeouts and bans.
func (s *Session) Unban(ctx context.Context, userID string) error {
	return s.act(ctx, func(api helix, room string) error {
		q := url.Values{"broadcaster_id": {room}, "moderator_id": {api.userID}, "user_id": {userID}}
		return api.do(ctx, http.MethodDelete, "/moderation/bans", q, nil, nil)
	})
}

// Send writes a message, as a reply if replyTo is set. In a Shared Chat, Twitch
// always delivers it to every channel.
func (s *Session) Send(ctx context.Context, text, replyTo string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return s.act(ctx, func(api helix, room string) error {
		body := map[string]any{"broadcaster_id": room, "sender_id": api.userID, "message": text}
		if replyTo != "" {
			body["reply_parent_message_id"] = replyTo
		}
		var out struct {
			Data []struct {
				Sent bool `json:"is_sent"`
				Drop struct {
					Code   string
					Detail string `json:"message"`
				} `json:"drop_reason"`
			}
		}
		if err := api.do(ctx, http.MethodPost, "/chat/messages", nil, body, &out); err != nil {
			return err
		}
		if len(out.Data) == 0 || out.Data[0].Sent {
			return nil
		}
		// The codes are Twitch's own, such as msg_duplicate or slow_mode.
		return Error(out.Data[0].Drop)
	})
}
