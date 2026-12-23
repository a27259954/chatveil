package twitch

import (
	"strconv"
	"strings"
	"time"
)

// IRC is one parsed line of Twitch IRC.
type IRC struct {
	Tags    map[string]string
	Prefix  string
	Command string
	Args    []string // the last one may be free text (its leading ':' is removed)
}

func (m IRC) Nick() string {
	nick, _, _ := strings.Cut(m.Prefix, "!")
	return nick
}

func (m IRC) Arg(i int) string {
	if i < len(m.Args) {
		return m.Args[i]
	}
	return ""
}

var tagUnescaper = strings.NewReplacer(`\s`, " ", `\:`, ";", `\\`, `\`, `\r`, "", `\n`, " ")

func ParseIRC(line string) IRC {
	var m IRC
	if strings.HasPrefix(line, "@") {
		var raw string
		raw, line, _ = strings.Cut(line[1:], " ")
		m.Tags = make(map[string]string, 20)
		for pair := range strings.SplitSeq(raw, ";") {
			k, v, _ := strings.Cut(pair, "=")
			m.Tags[k] = tagUnescaper.Replace(v)
		}
	}
	if strings.HasPrefix(line, ":") {
		m.Prefix, line, _ = strings.Cut(line[1:], " ")
	}
	m.Command, line, _ = strings.Cut(line, " ")
	for line != "" {
		if line[0] == ':' {
			m.Args = append(m.Args, line[1:])
			break
		}
		var arg string
		arg, line, _ = strings.Cut(line, " ")
		if arg != "" {
			m.Args = append(m.Args, arg)
		}
	}
	return m
}

type Fragment struct {
	Text string `json:"t"`
	URL  string `json:"u,omitempty"`
}

type Badge struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Item is one chat event for the window.
type Item struct {
	Kind      string     `json:"kind"` // msg | notice | clear | delete
	ID        string     `json:"id,omitempty"`
	UserID    string     `json:"userId,omitempty"`
	Login     string     `json:"login,omitempty"`
	Name      string     `json:"name,omitempty"`
	Color     string     `json:"color,omitempty"`
	Room      string     `json:"room,omitempty"`    // ID of the channel it was written in
	Shared    bool       `json:"shared,omitempty"`  // sent during a Shared Chat
	Foreign   bool       `json:"foreign,omitempty"` // from another channel
	Badges    []Badge    `json:"badges,omitempty"`
	Fragments []Fragment `json:"fragments,omitempty"`
	Action    bool       `json:"action,omitempty"`
	Protected bool       `json:"protected,omitempty"` // by the broadcaster or a moderator, who cannot be moderated
	Notice    string     `json:"notice,omitempty"`
	NoticeID  string     `json:"noticeId,omitempty"`
	Time      int64      `json:"time,omitempty"`
}

// parseUserItem reads a PRIVMSG or USERNOTICE. It also returns the badges
// ("name/version") whose images are still to be looked up.
//
// In a Shared Chat, messages from other channels are copied into this one:
// source-room-id is the original channel, and source-badges are the badges that
// the author has there.
func parseUserItem(m IRC) (Item, []string) {
	it := Item{
		Kind:   "msg",
		ID:     m.Tags["id"],
		UserID: m.Tags["user-id"],
		Login:  m.Nick(),
		Name:   m.Tags["display-name"],
		Color:  m.Tags["color"],
		Room:   m.Tags["room-id"],
		Time:   parseTime(m.Tags["tmi-sent-ts"]),
	}
	badges := m.Tags["badges"] // what the author is in this channel
	switch roleOf(strings.Split(badges, ",")) {
	case "broadcaster", "lead_moderator", "moderator":
		it.Protected = true
	}
	src := m.Tags["source-room-id"]
	it.Shared = src != ""
	if it.Shared && src != it.Room {
		it.Room = src
		it.Foreign = true
		badges = m.Tags["source-badges"]
	}
	if m.Command == "USERNOTICE" {
		it.Kind = "notice"
		it.Login = m.Tags["login"]
		it.Notice = m.Tags["system-msg"]
		it.NoticeID = m.Tags["msg-id"]
		if it.NoticeID == "sharedchatnotice" {
			it.NoticeID = m.Tags["source-msg-id"]
		}
	}
	if it.Name == "" {
		it.Name = it.Login
	}
	if badges == "" {
		return it, nil
	}
	return it, strings.Split(badges, ",")
}

func parseTime(raw string) int64 {
	if ms, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return ms
	}
	return time.Now().UnixMilli()
}

// stripAction unwraps /me messages.
func stripAction(text string) (string, bool) {
	if body, ok := strings.CutPrefix(text, "\x01ACTION "); ok {
		return strings.TrimSuffix(body, "\x01"), true
	}
	return text, false
}

type span struct {
	end int
	url string
}

// parseEmoteTag reads "id:0-4,6-10/id2:12-15". Positions count code points.
func parseEmoteTag(tag string, animated bool) map[int]span {
	if tag == "" {
		return nil
	}
	format := "static"
	if animated {
		format = "default"
	}
	spans := map[int]span{}
	for part := range strings.SplitSeq(tag, "/") {
		id, positions, _ := strings.Cut(part, ":")
		for pos := range strings.SplitSeq(positions, ",") {
			a, b, _ := strings.Cut(pos, "-")
			start, err1 := strconv.Atoi(a)
			end, err2 := strconv.Atoi(b)
			if err1 != nil || err2 != nil || start < 0 || end < start {
				continue
			}
			spans[start] = span{end + 1, "https://static-cdn.jtvnw.net/emoticons/v2/" + id + "/" + format + "/dark/2.0"}
		}
	}
	return spans
}

// fragments splits text into plain text and emotes. lookup finds third-party
// emotes, which are whole words.
func fragments(text string, native map[int]span, lookup func(string) string) []Fragment {
	runes := []rune(text)
	var out []Fragment
	plain := 0
	flush := func(to int) {
		if to > plain {
			out = append(out, Fragment{Text: string(runes[plain:to])})
		}
	}
	for i := 0; i < len(runes); {
		if s, ok := native[i]; ok && s.end <= len(runes) {
			flush(i)
			out = append(out, Fragment{Text: string(runes[i:s.end]), URL: s.url})
			i, plain = s.end, s.end
			continue
		}
		if runes[i] == ' ' || (i > 0 && runes[i-1] != ' ') {
			i++
			continue
		}
		end := i
		for end < len(runes) && runes[end] != ' ' {
			end++
		}
		if url := lookup(string(runes[i:end])); url != "" {
			flush(i)
			out = append(out, Fragment{Text: string(runes[i:end]), URL: url})
			i, plain = end, end
			continue
		}
		i++
	}
	flush(len(runes))
	return out
}
