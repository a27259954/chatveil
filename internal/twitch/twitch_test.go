package twitch

import (
	"reflect"
	"testing"
)

func none(string) string { return "" }

func TestParseUserItemSharedChat(t *testing.T) {
	own := ParseIRC("@badges=moderator/1;display-name=Amy;id=1;room-id=10;source-room-id=10;source-badges=moderator/1;user-id=5 :amy!amy@amy.tmi.twitch.tv PRIVMSG #host :hi there")
	it, badges := parseUserItem(own)
	if it.Foreign || !it.Shared || it.Room != "10" || it.Login != "amy" || own.Arg(1) != "hi there" || !reflect.DeepEqual(badges, []string{"moderator/1"}) {
		t.Fatalf("own message: %+v %v", it, badges)
	}

	it, badges = parseUserItem(ParseIRC("@badges=;id=2;room-id=10;source-room-id=20;source-badges=vip/1,subscriber/3 :bob!bob@bob.tmi.twitch.tv PRIVMSG #host :yo"))
	if !it.Foreign || !it.Shared || it.Room != "20" || it.Name != "bob" || !reflect.DeepEqual(badges, []string{"vip/1", "subscriber/3"}) {
		t.Fatalf("foreign message: %+v %v", it, badges)
	}

	// There is no source-room-id outside a Shared Chat.
	it, _ = parseUserItem(ParseIRC("@id=3;room-id=10 :c!c@c PRIVMSG #host :x"))
	if it.Foreign || it.Shared || it.Room != "10" {
		t.Fatalf("plain message: %+v", it)
	}
}

func TestParseSharedNotice(t *testing.T) {
	it, _ := parseUserItem(ParseIRC(`@id=4;login=dan;msg-id=sharedchatnotice;source-msg-id=resub;room-id=10;source-room-id=20;system-msg=Dan\ssubscribed\:\s3\smonths :tmi.twitch.tv USERNOTICE #host`))
	if it.Kind != "notice" || it.NoticeID != "resub" || it.Notice != "Dan subscribed; 3 months" || it.Room != "20" || it.Login != "dan" {
		t.Fatalf("%+v", it)
	}
}

func TestFragments(t *testing.T) {
	lookup := func(w string) string {
		if w == "KEKW" {
			return "k.webp"
		}
		return ""
	}
	// Positions count code points, also after Chinese text and emoji.
	got := fragments("你好😀 Kappa KEKW xKEKW", parseEmoteTag("25:4-8", false), lookup)
	want := []Fragment{
		{Text: "你好😀 "},
		{Text: "Kappa", URL: "https://static-cdn.jtvnw.net/emoticons/v2/25/static/dark/2.0"},
		{Text: " "}, {Text: "KEKW", URL: "k.webp"}, {Text: " xKEKW"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	// Malformed tags must not cause a crash.
	if got := fragments("hi", parseEmoteTag("1:0-99/2:x-y/3", false), none); !reflect.DeepEqual(got, []Fragment{{Text: "hi"}}) {
		t.Fatalf("got %+v", got)
	}
	if text, ok := stripAction("\x01ACTION waves\x01"); !ok || text != "waves" {
		t.Fatal(text, ok)
	}
}

func TestRoster(t *testing.T) {
	r := newRoster()
	r.join("zed", "amy", "justinfan123")
	r.join("left")
	r.part("left")
	r.spoke(Item{Login: "amy", Name: "Amy", Room: "10"}, []string{"moderator/1"})
	r.spoke(Item{Login: "bob", Name: "Bob", Room: "20"}, nil)

	want := []Group{
		{"10", []Viewer{{"amy", "Amy", "moderator", true}, {"zed", "zed", "", false}}},
		{"20", []Viewer{{"bob", "Bob", "", true}}},
	}
	if got := r.snapshot("10", nil, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("irc: %+v", got)
	}
	got := r.snapshot("10", []Viewer{{Login: "official", Name: "Official"}}, nil)
	if len(got[0].Viewers) != 1 || got[0].Viewers[0].Login != "official" {
		t.Fatalf("api: %+v", got)
	}
}

func TestParseChannel(t *testing.T) {
	for in, want := range map[string]string{
		" #Foo_1 ": "foo_1", "https://www.twitch.tv/Bar?x=1": "bar",
		"twitch.tv/popout/baz/chat": "baz", "中文": "", "": "", "a b": "",
	} {
		if got, err := ParseChannel(in); got != want || (err != nil) != (want == "") {
			t.Errorf("%q => %q, %v", in, got, err)
		}
	}
}

func TestMembership(t *testing.T) {
	s := &Session{roster: newRoster()}
	for _, line := range []string{
		":justinfan1.tmi.twitch.tv 353 justinfan1 = #host :justinfan1 amy bob",
		":cat!cat@cat.tmi.twitch.tv JOIN #host",
		":bob!bob@bob.tmi.twitch.tv PART #host",
	} {
		s.handle(t.Context(), ParseIRC(line))
	}
	got := s.roster.snapshot("1", nil, nil)[0].Viewers
	if len(got) != 2 || got[0].Login != "amy" || got[1].Login != "cat" {
		t.Fatalf("%+v", got)
	}
}
