package home

// Integration is one outside system the dashboard can be connected to.
type Integration struct {
	Key, Name string
	Connected bool
	// Detail says what it will bring and which phase of the plan it belongs
	// to.
	Detail string
}

// Integrations is the fixed list of outside systems, the same for every
// viewer. Nothing is connected in this build: each one says which phase of
// the plan brings it. Home Assistant's weather is not connected whatever a
// parent has typed in by hand.
func Integrations() []Integration {
	return []Integration{
		{
			Key: "home_assistant", Name: "Home Assistant",
			Detail: "Weather, sensors and controls. Phase 3: calendar and house signals, then Phase 6: home and speakers.",
		},
		{
			Key: "google_calendar", Name: "Google Calendar",
			Detail: "Both parents' calendars, flights included. Phase 3: calendar and house signals.",
		},
		{
			Key: "gmail", Name: "Gmail",
			Detail: "School and activity emails turned into dates. Phase 9: voice and AI.",
		},
		{
			Key: "budget", Name: "Budget",
			Detail: "YNAB first, Actual Budget later. Bars without amounts. Phase 7: money.",
		},
		{
			Key: "immich", Name: "Immich",
			Detail: "A photo collage when the wall is idle. Phase 3: calendar and house signals.",
		},
		{
			Key: "strava", Name: "Strava",
			Detail: "Runs and workouts that tick goal steps by themselves. Phase 8: fitness.",
		},
		{
			Key: "plex_seerr", Name: "Plex and Seerr",
			Detail: "The review queue, search and requests. Phase 4: movies.",
		},
		{
			Key: "voice", Name: "Voice",
			Detail: "Talk to the wall, and a local voice for Read to me. Phase 9: voice and AI.",
		},
		{
			Key: "authentik", Name: "Authentik",
			Detail: "Sign in on a phone or laptop without enrolling it. Phase 2: onto the cluster.",
		},
	}
}
