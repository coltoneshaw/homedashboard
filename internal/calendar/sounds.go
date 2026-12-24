package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// soundsKey is the key the wall's sound settings are kept under in
// module_settings. They are the calendar module's: what chimes is a
// calendar, and the settings go when the module's data does.
const soundsKey = "sounds"

// Defaults for a calendar nobody has set, and for a value that does not fit.
const (
	defaultMinutes = 5
	defaultStart   = "21:00"
	defaultEnd     = "07:00"
)

type quietHours struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"`
	End     string `json:"end"`
}

type feedSound struct {
	FeedID        int64 `json:"feedId"`
	Chime         bool  `json:"chime"`
	MinutesBefore int   `json:"minutesBefore"`
}

// sounds is the stored settings object.
type sounds struct {
	Muted      bool        `json:"muted"`
	QuietHours quietHours  `json:"quietHours"`
	Calendars  []feedSound `json:"calendars"`
}

// clockMinutes reads "HH:MM" as minutes after midnight.
func clockMinutes(s string) (int, bool) {
	h, m, ok := strings.Cut(s, ":")
	if !ok || len(h) != 2 || len(m) != 2 {
		return 0, false
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, false
	}
	return hh*60 + mm, true
}

// parseSounds reads the stored settings. It never fails: a value that is
// not an object gives the defaults whole, a time that is not "HH:MM" and a
// minutes value other than 5 or 10 are put back, and a feed listed twice
// keeps its first entry.
func parseSounds(raw []byte) sounds {
	out := sounds{QuietHours: quietHours{Start: defaultStart, End: defaultEnd}, Calendars: []feedSound{}}
	var stored sounds
	if json.Unmarshal(raw, &stored) != nil {
		return out
	}
	out.Muted = stored.Muted
	out.QuietHours.Enabled = stored.QuietHours.Enabled
	if _, ok := clockMinutes(stored.QuietHours.Start); ok {
		out.QuietHours.Start = stored.QuietHours.Start
	}
	if _, ok := clockMinutes(stored.QuietHours.End); ok {
		out.QuietHours.End = stored.QuietHours.End
	}
	seen := map[int64]bool{}
	for _, c := range stored.Calendars {
		if c.FeedID < 1 || seen[c.FeedID] {
			continue
		}
		seen[c.FeedID] = true
		if c.MinutesBefore != 5 && c.MinutesBefore != 10 {
			c.MinutesBefore = defaultMinutes
		}
		out.Calendars = append(out.Calendars, c)
	}
	return out
}

// quietAt says whether the wall is quiet at this moment: quiet hours are on
// and the time of day is inside them. The window starts at Start and ends
// just before End, and wraps past midnight when End is the earlier. Equal
// times are no window.
func (q quietHours) quietAt(t time.Time) bool {
	if !q.Enabled {
		return false
	}
	start, ok1 := clockMinutes(q.Start)
	end, ok2 := clockMinutes(q.End)
	if !ok1 || !ok2 || start == end {
		return false
	}
	now := t.Hour()*60 + t.Minute()
	if start < end {
		return now >= start && now < end
	}
	return now >= start || now < end
}

// merge is the settings over the calendars it is given: a calendar with no
// entry does not chime. Feeds hidden from the wall are left out. The caller
// has already dropped the calendars its reader may not see.
func (s sounds) merge(feeds []feed, now time.Time) wire.Sounds {
	out := wire.Sounds{
		Muted:      s.Muted,
		QuietHours: wire.SoundsQuietHours{Enabled: s.QuietHours.Enabled, Start: s.QuietHours.Start, End: s.QuietHours.End},
		QuietNow:   s.QuietHours.quietAt(now),
		Calendars:  []wire.SoundsFeed{},
	}
	for i := range feeds {
		if feeds[i].Shows == showsHidden {
			continue
		}
		row := wire.SoundsFeed{FeedID: feeds[i].ID, Name: feeds[i].Name, MinutesBefore: defaultMinutes}
		if j := slices.IndexFunc(s.Calendars, func(c feedSound) bool { return c.FeedID == feeds[i].ID }); j >= 0 {
			row.Chime, row.MinutesBefore = s.Calendars[j].Chime, s.Calendars[j].MinutesBefore
		}
		out.Calendars = append(out.Calendars, row)
	}
	return out
}

func (s *Service) soundsRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-calendar-sounds", http.MethodGet, "/calendar/sounds",
		"The wall's sound settings", "Calendar", auth.CapWall,
		kit.Describe("Mute, quiet hours and which calendars chime, merged with the calendars on the wall. "+
			"quietNow says whether quiet hours are on and it is inside them, by the household's clock.")), s.getSounds)
	huma.Register(api, kit.Op("set-calendar-sounds", http.MethodPut, "/calendar/sounds",
		"Change the wall's sound settings", "Calendar", auth.CapParent,
		kit.Describe("Replaces the settings. Parents only. A feed id that is not a calendar is dropped; a calendar left out does not chime."),
		kit.Tells("calendar.sounds_changed", ID)), s.setSounds)
}

type soundsOutput struct {
	Body wire.Sounds
}

type setSoundsInput struct {
	Body wire.SoundsInput
}

func (s *Service) readSounds(ctx context.Context) (*soundsOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, err
	}
	raw, err := s.deps.DB.ModuleSettings(ctx, soundsKey)
	if err != nil {
		return nil, fmt.Errorf("calendar: sounds: %w", err)
	}
	feeds, err := listFeeds(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("calendar: sounds: %w", err)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("calendar: sounds: %w", err)
	}
	// A calendar the reader was not shown is, to them, not there: the same
	// test the events read makes.
	feeds = slices.DeleteFunc(feeds, func(f feed) bool {
		return !sight.Can(true, feedThing(f.ID), feedsThing)
	})
	return &soundsOutput{Body: parseSounds(raw).merge(feeds, local.Now)}, nil
}

// QuietNow says whether the wall is in the quiet hours a parent set for its
// sounds, by the household's clock: what home.QuietHours offers other
// modules, so a sound made on request keeps the same rule.
func (s *Service) QuietNow(ctx context.Context) (bool, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return false, err
	}
	raw, err := s.deps.DB.ModuleSettings(ctx, soundsKey)
	if err != nil {
		return false, fmt.Errorf("calendar: quiet hours: %w", err)
	}
	return parseSounds(raw).QuietHours.quietAt(local.Now), nil
}

func (s *Service) getSounds(ctx context.Context, _ *struct{}) (*soundsOutput, error) {
	out, err := s.readSounds(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

func (s *Service) setSounds(ctx context.Context, in *setSoundsInput) (*soundsOutput, error) {
	feeds, err := listFeeds(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	b := in.Body
	if start, end := b.QuietHours.Start, b.QuietHours.End; start == "" || end == "" {
		return nil, kit.Invalid("Quiet hours need a start and an end.")
	}
	stored := sounds{
		Muted:      b.Muted,
		QuietHours: quietHours{Enabled: b.QuietHours.Enabled, Start: b.QuietHours.Start, End: b.QuietHours.End},
		Calendars:  []feedSound{},
	}
	seen := map[int64]bool{}
	for _, c := range b.Calendars {
		if c.MinutesBefore != 5 && c.MinutesBefore != 10 {
			return nil, kit.Invalid("A chime is 5 or 10 minutes before.")
		}
		known := slices.ContainsFunc(feeds, func(f feed) bool { return f.ID == c.FeedID })
		if !known || seen[c.FeedID] {
			continue
		}
		seen[c.FeedID] = true
		stored.Calendars = append(stored.Calendars, feedSound{FeedID: c.FeedID, Chime: c.Chime, MinutesBefore: c.MinutesBefore})
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := s.deps.DB.ModuleSettingsSet(ctx, soundsKey, raw); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out, err := s.readSounds(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}
