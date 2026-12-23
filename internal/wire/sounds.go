package wire

// SoundsQuietHours is the window in which the wall makes no sound. It may
// wrap past midnight: 21:00 to 07:00 is the night. Equal times are an empty
// window.
type SoundsQuietHours struct {
	Enabled bool `json:"enabled"`
	// Start and End are times of day in the household's time zone, "HH:MM".
	Start string `json:"start" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	End   string `json:"end" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
}

// SoundsFeedInput is one calendar's chime, as a parent sets it.
type SoundsFeedInput struct {
	FeedID int64 `json:"feedId" minimum:"1"`
	Chime  bool  `json:"chime"`
	// MinutesBefore is how long before an event the chime plays.
	MinutesBefore int `json:"minutesBefore" enum:"5,10" tstype:"5 | 10"`
}

// SoundsInput is what a parent sets for the wall's sounds. A feed id that is
// not a calendar is dropped; a calendar left out does not chime.
type SoundsInput struct {
	Muted      bool              `json:"muted"`
	QuietHours SoundsQuietHours  `json:"quietHours"`
	Calendars  []SoundsFeedInput `json:"calendars" nullable:"false" maxItems:"50"`
}

// SoundsFeed is one calendar on the wall with whether it chimes.
type SoundsFeed struct {
	FeedID        int64  `json:"feedId"`
	Name          string `json:"name"`
	Chime         bool   `json:"chime"`
	MinutesBefore int    `json:"minutesBefore" tstype:"5 | 10"`
}

// Sounds is the wall's sound settings merged with the calendars it shows.
type Sounds struct {
	Muted      bool             `json:"muted"`
	QuietHours SoundsQuietHours `json:"quietHours"`
	// QuietNow is true while quiet hours are on and it is inside them, by the
	// household's clock.
	QuietNow  bool         `json:"quietNow"`
	Calendars []SoundsFeed `json:"calendars" nullable:"false"`
}
