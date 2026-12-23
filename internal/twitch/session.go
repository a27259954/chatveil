package twitch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	ircURL      = "wss://irc-ws.chat.twitch.tv:443"
	joinTimeout = 10 * time.Second
	readTimeout = 6 * time.Minute // Twitch sends a PING about every 5 minutes
	maxBackoff  = 30 * time.Second
)

var validLogin = regexp.MustCompile(`^[a-z0-9_]{1,25}$`)

// ParseChannel accepts a login, "#login" or any twitch.tv channel link.
func ParseChannel(input string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(input))
	if _, after, ok := strings.Cut(s, "twitch.tv/"); ok {
		s = strings.TrimPrefix(after, "popout/")
		s, _, _ = strings.Cut(s, "/")
		s, _, _ = strings.Cut(s, "?")
	}
	s = strings.TrimLeft(s, "#@")
	if !validLogin.MatchString(s) {
		return "", Error{Code: "badChannel"}
	}
	return s, nil
}

// Status is one of connecting, connected, reconnecting and notfound.
type Status string

type Handlers struct {
	Item   func(Item)
	Rooms  func([]RoomInfo)
	Status func(Status)
}

// Session follows one channel, along with the channels it shares its chat with.
type Session struct {
	channel string
	auth    *Auth
	on      Handlers
	assets  *assetStore
	roster  *roster
	cancel  context.CancelFunc
	refresh chan struct{}
	sharing bool // whether the last message was in a Shared Chat; only used by runIRC

	mu        sync.Mutex
	roomID    string
	modFor    string               // user ID confirmed to be a moderator here
	notModFor string               // user ID confirmed not to be one
	partners  map[string]time.Time // channel ID -> last seen in the Shared Chat
	rooms     []RoomInfo
	official  officialList
	roles     map[string]string // login -> role; only known in the user's own channel
	rolesAt   time.Time
}

func Start(channel string, animated bool, auth *Auth, on Handlers) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{
		channel: channel, auth: auth, on: on, cancel: cancel,
		assets: newAssetStore(animated), roster: newRoster(),
		refresh: make(chan struct{}, 1), partners: map[string]time.Time{},
	}
	s.assets.ensure(ctx, "")
	go s.runIRC(ctx)
	go s.runInfo(ctx)
	return s
}

func (s *Session) Stop() { s.cancel() }

// room is the channel ID, or empty before the chat has been joined.
func (s *Session) room() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.roomID
}

func (s *Session) runIRC(ctx context.Context) {
	backoff := time.Second
	status := Status("connecting")
	for ctx.Err() == nil {
		s.on.Status(status)
		joined, err := s.connect(ctx)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, errNotFound) {
			s.on.Status("notfound")
			return
		}
		slog.Warn("irc disconnected", "error", err)
		if joined {
			backoff = time.Second
		}
		status = "reconnecting"
		s.on.Status(status)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

var (
	errNotFound  = errors.New("channel not found")
	errReconnect = errors.New("server asked to reconnect")
)

// connect runs a single connection until it ends. All writes happen in this
// goroutine, so they need no lock.
func (s *Session) connect(ctx context.Context) (joined bool, err error) {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, ircURL, nil)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()

	s.roster.reset()
	for _, line := range []string{
		"CAP REQ :twitch.tv/tags twitch.tv/commands twitch.tv/membership",
		fmt.Sprintf("NICK justinfan%d", 10000+rand.IntN(80000)), // anonymous, read-only
		"JOIN #" + s.channel,
	} {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
			return false, err
		}
	}

	joinBy := time.Now().Add(joinTimeout)
	for {
		deadline := joinBy
		if joined {
			deadline = time.Now().Add(readTimeout)
		}
		_ = conn.SetReadDeadline(deadline)
		_, data, err := conn.ReadMessage()
		if err != nil {
			var timeout interface{ Timeout() bool }
			if !joined && errors.As(err, &timeout) && timeout.Timeout() {
				return false, errNotFound // Twitch does not answer at all for unknown channels
			}
			return joined, err
		}
		for line := range strings.SplitSeq(string(data), "\r\n") {
			if line == "" {
				continue
			}
			m := ParseIRC(line)
			switch m.Command {
			case "PING":
				if err := conn.WriteMessage(websocket.TextMessage, []byte("PONG :"+m.Arg(0))); err != nil {
					return joined, err
				}
			case "RECONNECT":
				return joined, errReconnect
			case "ROOMSTATE":
				if id := m.Tags["room-id"]; id != "" && !joined {
					joined = true
					s.mu.Lock()
					s.roomID = id
					s.mu.Unlock()
					s.assets.ensure(ctx, id)
					s.RefreshInfo()
					s.on.Status("connected")
				}
			default:
				s.handle(ctx, m)
			}
		}
	}
}

func (s *Session) handle(ctx context.Context, m IRC) {
	switch m.Command {
	case "PRIVMSG", "USERNOTICE":
		s.handleMessage(ctx, m)
	case "CLEARCHAT":
		// Without a target, the whole chat is cleared.
		s.on.Item(Item{Kind: "clear", UserID: m.Tags["target-user-id"]})
	case "CLEARMSG":
		s.on.Item(Item{Kind: "delete", ID: m.Tags["target-msg-id"]})
	case "353":
		s.roster.join(strings.Fields(m.Arg(3))...)
	case "JOIN":
		s.roster.join(m.Nick())
	case "PART":
		s.roster.part(m.Nick())
	}
}

func (s *Session) handleMessage(ctx context.Context, m IRC) {
	it, badges := parseUserItem(m)
	if m.Command == "PRIVMSG" && it.Shared != s.sharing { // a Shared Chat has just started or ended
		s.sharing = it.Shared
		s.RefreshInfo()
	}
	if it.Foreign {
		s.assets.ensure(ctx, it.Room)
		s.mu.Lock()
		_, known := s.partners[it.Room]
		s.partners[it.Room] = time.Now()
		s.mu.Unlock()
		if !known {
			s.RefreshInfo()
		}
	}
	s.roster.spoke(it, badges)
	for _, b := range badges {
		if u := s.assets.badge(it.Room, b); u != "" {
			name, _, _ := strings.Cut(b, "/")
			it.Badges = append(it.Badges, Badge{name, u})
		}
	}
	text, action := stripAction(m.Arg(1))
	it.Action = action
	it.Fragments = fragments(text, parseEmoteTag(m.Tags["emotes"], s.assets.animated),
		func(w string) string { return s.assets.emote(it.Room, w) })
	s.on.Item(it)
}
