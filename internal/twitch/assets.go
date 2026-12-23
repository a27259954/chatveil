package twitch

import (
	"context"
	"log/slog"
	"maps"
	"strings"
	"sync"
)

// assets are the badges and third-party emotes of one channel, or the global
// ones.
type assets struct {
	badges map[string]string // "name/version" -> image
	emotes map[string]string // emote code -> image
}

// assetStore keeps channels apart, so that Shared Chat messages show the
// subscriber badges and emotes of the channel they come from.
type assetStore struct {
	mu       sync.RWMutex
	animated bool
	rooms    map[string]*assets // "" is global
}

func newAssetStore(animated bool) *assetStore {
	return &assetStore{animated: animated, rooms: map[string]*assets{}}
}

func (s *assetStore) badge(room, key string) string {
	return s.find(room, func(a *assets) string { return a.badges[key] })
}

func (s *assetStore) emote(room, word string) string {
	return s.find(room, func(a *assets) string { return a.emotes[word] })
}

// find looks in the channel first, then in the global set.
func (s *assetStore) find(room string, get func(*assets) string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, id := range [2]string{room, ""} {
		if a := s.rooms[id]; a != nil {
			if u := get(a); u != "" {
				return u
			}
		}
	}
	return ""
}

// ensure loads a channel in the background the first time it is seen.
func (s *assetStore) ensure(ctx context.Context, room string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, known := s.rooms[room]; known {
		return
	}
	a := &assets{badges: map[string]string{}, emotes: map[string]string{}}
	s.rooms[room] = a
	for name, load := range map[string]func(context.Context, string) (map[string]string, error){
		"badges": loadBadges, "bttv": s.loadBTTV, "ffz": loadFFZ, "7tv": s.load7TV,
	} {
		go func() {
			m, err := load(ctx, room)
			if err != nil {
				// A 404 only means that the channel does not use the service.
				slog.Debug("asset load failed", "source", name, "room", room, "error", err)
				return
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			target := a.emotes
			if name == "badges" {
				target = a.badges
			}
			maps.Copy(target, m)
		}()
	}
}

type bttvEmote struct{ ID, Code string }

func (s *assetStore) loadBTTV(ctx context.Context, room string) (map[string]string, error) {
	var list []bttvEmote
	if room == "" {
		if err := getJSON(ctx, "https://api.betterttv.net/3/cached/emotes/global", &list); err != nil {
			return nil, err
		}
	} else {
		var out struct{ ChannelEmotes, SharedEmotes []bttvEmote }
		if err := getJSON(ctx, "https://api.betterttv.net/3/cached/users/twitch/"+room, &out); err != nil {
			return nil, err
		}
		list = append(out.ChannelEmotes, out.SharedEmotes...)
	}
	variant := "/static/1x.webp"
	if s.animated {
		variant = "/1x.webp"
	}
	m := make(map[string]string, len(list))
	for _, e := range list {
		m[e.Code] = "https://cdn.betterttv.net/emote/" + e.ID + variant
	}
	return m, nil
}

func loadFFZ(ctx context.Context, room string) (map[string]string, error) {
	u := "https://api.frankerfacez.com/v1/set/global"
	if room != "" {
		u = "https://api.frankerfacez.com/v1/room/id/" + room
	}
	var out struct {
		Sets map[string]struct {
			Emoticons []struct {
				Name string
				URLs map[string]string
			}
		}
	}
	if err := getJSON(ctx, u, &out); err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, set := range out.Sets {
		for _, e := range set.Emoticons {
			if img := e.URLs["1"]; img != "" {
				if strings.HasPrefix(img, "//") {
					img = "https:" + img
				}
				m[e.Name] = img
			}
		}
	}
	return m, nil
}

type sevenTVSet struct {
	Emotes []struct {
		Name string
		Data struct {
			Animated bool
			Host     struct{ URL string }
		}
	}
}

func (s *assetStore) load7TV(ctx context.Context, room string) (map[string]string, error) {
	var set sevenTVSet
	if room == "" {
		if err := getJSON(ctx, "https://7tv.io/v3/emote-sets/global", &set); err != nil {
			return nil, err
		}
	} else {
		var out struct {
			EmoteSet sevenTVSet `json:"emote_set"`
		}
		if err := getJSON(ctx, "https://7tv.io/v3/users/twitch/"+room, &out); err != nil {
			return nil, err
		}
		set = out.EmoteSet
	}
	m := make(map[string]string, len(set.Emotes))
	for _, e := range set.Emotes {
		if e.Data.Host.URL == "" {
			continue
		}
		file := "/1x.webp"
		if e.Data.Animated && !s.animated {
			file = "/1x_static.webp"
		}
		m[e.Name] = "https:" + e.Data.Host.URL + file
	}
	return m, nil
}
