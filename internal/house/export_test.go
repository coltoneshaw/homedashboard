package house

import "time"

// ShortenLink makes the link's clocks short enough for a test.
func ShortenLink(s *Service, hello, heartbeat, pong time.Duration) {
	s.linkTimes.hello, s.linkTimes.heartbeat, s.linkTimes.pong = hello, heartbeat, pong
}
