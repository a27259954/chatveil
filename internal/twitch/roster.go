package twitch

import (
	"context"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

type Viewer struct {
	Login string `json:"login"`
	Name  string `json:"name"`
	Role  string `json:"role,omitempty"` // broadcaster | lead_moderator | moderator | vip
	Spoke bool   `json:"spoke,omitempty"`
}

// Group is the list for one channel. Viewers of other channels are only known
// once they have written something.
type Group struct {
	Room    string   `json:"room"`
	Viewers []Viewer `json:"viewers"`
}

// Roster is everything that the chatter panel shows.
type Roster struct {
	Source string  `json:"source"`         // irc | api
	Note   string  `json:"note,omitempty"` // notModerator | unavailable
	Total  int     `json:"total"`
	Groups []Group `json:"groups"`
}

type roster struct {
	mu       sync.Mutex
	present  map[string]bool              // logins seen in IRC JOIN/PART
	speakers map[string]map[string]Viewer // channel ID -> login -> author
}

const (
	maxSpeakersPerRoom = 5000
	chattersCache      = 30 * time.Second
	rolesCache         = 5 * time.Minute
)

func newRoster() *roster {
	return &roster{present: map[string]bool{}, speakers: map[string]map[string]Viewer{}}
}

func (r *roster) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	clear(r.present)
}

func (r *roster) join(logins ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, l := range logins {
		if l != "" && !strings.HasPrefix(l, "justinfan") {
			r.present[l] = true
		}
	}
}

func (r *roster) part(login string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.present, login)
}

func (r *roster) spoke(it Item, badges []string) {
	if it.Login == "" {
		return
	}
	v := Viewer{Login: it.Login, Name: it.Name, Role: roleOf(badges), Spoke: true}
	r.mu.Lock()
	defer r.mu.Unlock()
	room := r.speakers[it.Room]
	if room == nil {
		room = map[string]Viewer{}
		r.speakers[it.Room] = room
	}
	if _, known := room[it.Login]; known || len(room) < maxSpeakersPerRoom {
		room[it.Login] = v
	}
}

// roleOf reads the role from badges ("name/version").
func roleOf(badges []string) string {
	role := ""
	for _, b := range badges {
		switch name, _, _ := strings.Cut(b, "/"); name {
		case "broadcaster", "lead_moderator", "moderator":
			return name
		case "vip":
			role = name
		}
	}
	return role
}

// snapshot merges who is present with who has written something. The official
// list, if there is one, decides who is present. Lists carry no roles: they come
// from the badges of people who have written, and from roles for the others.
func (r *roster) snapshot(mainRoom string, official []Viewer, roles map[string]string) []Group {
	r.mu.Lock()
	defer r.mu.Unlock()

	known := r.speakers[mainRoom]
	var list []Viewer
	if official != nil {
		for _, v := range official {
			if s, ok := known[v.Login]; ok {
				v = s
			}
			list = append(list, v)
		}
	} else {
		for login := range r.present {
			if _, ok := known[login]; !ok {
				list = append(list, Viewer{Login: login, Name: login})
			}
		}
		// IRC has no full list for large channels, so always add everyone who has
		// written something.
		list = slices.AppendSeq(list, maps.Values(known))
	}
	for i, v := range list {
		if v.Role == "" {
			list[i].Role = roles[v.Login]
		}
	}
	groups := []Group{{Room: mainRoom, Viewers: sortViewers(list)}}

	for _, id := range slices.Sorted(maps.Keys(r.speakers)) {
		if id != mainRoom {
			groups = append(groups, Group{Room: id, Viewers: sortViewers(slices.Collect(maps.Values(r.speakers[id])))})
		}
	}
	return groups
}

func sortViewers(vs []Viewer) []Viewer {
	rank := map[string]int{"broadcaster": 0, "lead_moderator": 1, "moderator": 2, "vip": 3, "": 4}
	slices.SortFunc(vs, func(a, b Viewer) int {
		if d := rank[a.Role] - rank[b.Role]; d != 0 {
			return d
		}
		return strings.Compare(a.Login, b.Login)
	})
	return vs
}

// officialList is the cached chatter list from Helix.
type officialList struct {
	viewers []Viewer // nil if the list is not available
	total   int
	note    string // why it is not available
	at      time.Time
}

// Roster is only called while the chatter panel is open, so it costs nothing
// the rest of the time.
func (s *Session) Roster(ctx context.Context) Roster {
	s.mu.Lock()
	room, official := s.roomID, s.official
	s.mu.Unlock()

	if api, err := s.auth.client(ctx); err != nil {
		official = officialList{}
	} else if room != "" && time.Since(official.at) > chattersCache {
		s.updateRoles(ctx, api, room)
		official = s.fetchOfficial(ctx, api, room)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.official = official
	roles := map[string]string{s.channel: "broadcaster"}
	maps.Copy(roles, s.roles)
	r := Roster{Source: "irc", Note: official.note, Groups: s.roster.snapshot(room, official.viewers, roles)}
	r.Total = len(r.Groups[0].Viewers)
	if official.viewers != nil {
		r.Source, r.Total = "api", official.total
	}
	return r
}

func (s *Session) fetchOfficial(ctx context.Context, api helix, room string) officialList {
	viewers, total, err := api.chatters(ctx, room)
	switch {
	case err == nil:
		return officialList{viewers: append([]Viewer{}, viewers...), total: total, at: time.Now()}
	case hasStatus(err, http.StatusForbidden):
		return officialList{note: "notModerator", at: time.Now()}
	}
	s.auth.invalidate(err)
	return officialList{note: "unavailable", at: time.Now()}
}

func (s *Session) updateRoles(ctx context.Context, api helix, room string) {
	s.mu.Lock()
	fresh := time.Since(s.rolesAt) < rolesCache
	s.mu.Unlock()
	if api.userID != room || fresh {
		return
	}
	roles, err := api.roles(ctx)
	if err != nil {
		slog.Warn("role list unavailable", "error", err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roles, s.rolesAt = roles, time.Now()
}
