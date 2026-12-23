package twitch

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// fakeTwitch records the requests it gets and answers with the given status and
// body.
func fakeTwitch(t *testing.T, userID string) (s *Session, reply func(int, string), last func() (string, string)) {
	t.Helper()
	status, body, request, payload := 204, "", "", ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		request, payload = r.Method+" "+r.URL.RequestURI(), string(raw)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	old := helixURL
	helixURL = srv.URL
	t.Cleanup(func() { helixURL = old; srv.Close() })
	auth := &Auth{tok: &token{Access: "x", UserID: userID, Expiry: time.Now().Add(time.Hour)}}
	return &Session{roomID: "10", auth: auth},
		func(st int, b string) { status, body = st, b },
		func() (string, string) { return request, payload }
}

func TestModeration(t *testing.T) {
	s, reply, last := fakeTwitch(t, "5")
	ctx := context.Background()

	if err := s.DeleteMessage(ctx, "abc"); err != nil {
		t.Fatal(err)
	}
	if req, _ := last(); req != "DELETE /moderation/chat?broadcaster_id=10&message_id=abc&moderator_id=5" {
		t.Fatal(req)
	}
	// A delete without a message ID would clear the whole chat. Never send it.
	reply(500, "")
	if err := s.DeleteMessage(ctx, ""); err != (Error{Code: "cannotDelete"}) {
		t.Fatal("empty id must be refused locally:", err)
	}

	reply(200, "{}")
	for seconds, want := range map[int]string{600: `{"data":{"duration":600,"user_id":"7"}}`, 0: `{"data":{"user_id":"7"}}`} {
		if err := s.Ban(ctx, "7", seconds); err != nil {
			t.Fatal(err)
		}
		if req, body := last(); req != "POST /moderation/bans?broadcaster_id=10&moderator_id=5" || body != want {
			t.Fatal(req, body)
		}
	}

	for status, want := range map[int]Error{
		401: {Code: "sessionExpired"}, 403: {Code: "notModerator"}, 404: {Code: "messageGone"}, 429: {Code: "busy"}, 400: {"rejected", "no"},
	} {
		s.auth.tok = &token{Access: "x", UserID: "5", Expiry: time.Now().Add(time.Hour)}
		reply(status, `{"message":"no"}`)
		if err := s.DeleteMessage(ctx, "abc"); err != want {
			t.Fatalf("%d: %v", status, err)
		}
	}
}

func TestSend(t *testing.T) {
	s, reply, last := fakeTwitch(t, "5")
	ctx := context.Background()
	reply(200, `{"data":[{"message_id":"m","is_sent":true}]}`)
	if err := s.Send(ctx, " hi ", "parent"); err != nil {
		t.Fatal(err)
	}
	_, body := last()
	var got map[string]string
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got["message"] != "hi" || got["reply_parent_message_id"] != "parent" || got["broadcaster_id"] != "10" || got["sender_id"] != "5" {
		t.Fatal(body)
	}
	reply(200, `{"data":[{"is_sent":false,"drop_reason":{"code":"msg_duplicate","message":"dup"}}]}`)
	if err := s.Send(ctx, "hi", ""); err != (Error{"msg_duplicate", "dup"}) {
		t.Fatal(err)
	}
}

func TestRole(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		user   string
		status int
		want   string
	}{{"10", 500, "broadcaster"}, {"5", 200, "moderator"}, {"5", 403, ""}, {"5", 503, ""}} {
		s, reply, _ := fakeTwitch(t, c.user)
		reply(c.status, "{}")
		api, _ := s.auth.client(ctx)
		if got := s.role(ctx, api, "10"); got != c.want {
			t.Fatalf("%+v: got %q", c, got)
		}
		// A clear answer is remembered. A temporary failure is tried again.
		reply(200, "{}")
		again := c.want
		if c.status == 503 {
			again = "moderator"
		}
		if got := s.role(ctx, api, "10"); got != again {
			t.Fatalf("second %+v: got %q", c, got)
		}
	}
}

func TestProtected(t *testing.T) {
	for badges, want := range map[string]bool{"moderator/1": true, "broadcaster/1,subscriber/0": true, "lead_moderator/1": true, "vip/1": false, "": false} {
		// Only the role in this channel counts: moderators of another channel are
		// ordinary viewers here.
		it, _ := parseUserItem(ParseIRC("@badges=" + badges + ";id=1;room-id=10;source-room-id=20;source-badges=moderator/1 :a!a@a PRIVMSG #h :x"))
		if it.Protected != want {
			t.Fatalf("%q: %v", badges, it.Protected)
		}
	}
}
