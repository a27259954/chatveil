package twitch

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestRosterRoles(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/chat/chatters":
			_, _ = io.WriteString(w, `{"total":6,"data":[{"user_login":"zed","user_name":"Zed"},{"user_login":"amod","user_name":"AMod"},{"user_login":"bmod","user_name":"BMod"},{"user_login":"lead","user_name":"Lead"},{"user_login":"vv","user_name":"VV"},{"user_login":"host","user_name":"Host"}]}`)
		case r.URL.Path == "/channels/vips":
			calls++
			_, _ = io.WriteString(w, `{"data":[{"user_login":"vv"}]}`)
		case r.URL.Query().Get("after") == "":
			_, _ = io.WriteString(w, `{"data":[{"user_login":"amod"},{"user_login":"lead"}],"pagination":{"cursor":"p2"}}`)
		default:
			_, _ = io.WriteString(w, `{"data":[{"user_login":"bmod"}],"pagination":{}}`)
		}
	}))
	defer srv.Close()
	old := helixURL
	helixURL = srv.URL
	defer func() { helixURL = old }()

	get := func(userID string) map[string]string {
		s := &Session{channel: "host", roomID: "10", roster: newRoster(),
			auth: &Auth{tok: &token{UserID: userID, Expiry: time.Now().Add(time.Hour)}}}
		// Only the badge on a message tells lead moderators apart.
		s.roster.spoke(Item{Login: "lead", Name: "Lead", Room: "10"}, []string{"lead_moderator/1", "subscriber/3"})
		s.Roster(context.Background())
		got := map[string]string{}
		for _, v := range s.Roster(context.Background()).Groups[0].Viewers {
			got[v.Login] = v.Role
		}
		return got
	}

	own := get("10")
	for login, want := range map[string]string{"host": "broadcaster", "lead": "lead_moderator", "amod": "moderator", "bmod": "moderator", "vv": "vip", "zed": ""} {
		if own[login] != want {
			t.Errorf("own channel, %s: got %q want %q", login, own[login], want)
		}
	}
	if calls != 1 {
		t.Errorf("role list fetched %d times", calls)
	}
	// Moderators cannot look up roles, but the broadcaster and people who have
	// written must still be right.
	other := get("5")
	if other["host"] != "broadcaster" || other["lead"] != "lead_moderator" || other["amod"] != "" || calls != 1 {
		t.Errorf("other channel: %v, calls %d", other, calls)
	}
}

func TestUpdatePartners(t *testing.T) {
	old := time.Now().Add(-time.Minute)
	s := &Session{partners: map[string]time.Time{"left": old}}
	// Channels where nobody has written yet are listed; ones that left are not.
	if got := s.updatePartners("10", []string{"10", "30", "20"}, true); !slices.Equal(got, []string{"20", "30"}) {
		t.Fatal(got)
	}
	// Without a list from Twitch, keep the channels seen recently.
	s.partners["20"] = old
	if got := s.updatePartners("10", nil, false); !slices.Equal(got, []string{"20", "30"}) {
		t.Fatal(got)
	}
	// The session is over.
	s.partners["30"] = old
	if got := s.updatePartners("10", nil, true); len(got) != 0 {
		t.Fatal(got)
	}
}
