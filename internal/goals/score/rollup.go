package score

// Rollup is how the tracks under a container stand: how many have each
// status, and the worst of them. No mean is taken across goals and no amount
// is added across them.
type Rollup struct {
	OnTrack, Push, Behind, Over, None int
	Worst                             Health // over, then behind, push, on_track; none when nothing inside has a status
}

// Count rolls a flat list of facts up for a container: every track under it,
// at any depth, that the viewer may see. The order of the list does not
// matter. The kernel knows nothing about containers; the service walks the
// tree.
func Count(facts []Facts) Rollup {
	var r Rollup
	for i := range facts {
		switch facts[i].Health {
		case OnTrack:
			r.OnTrack++
		case Push:
			r.Push++
		case Behind:
			r.Behind++
		case Over:
			r.Over++
		case NoHealth:
			r.None++
		default: // a status the kernel does not give is no status
			r.None++
		}
	}
	switch {
	case r.Over > 0:
		r.Worst = Over
	case r.Behind > 0:
		r.Worst = Behind
	case r.Push > 0:
		r.Worst = Push
	case r.OnTrack > 0:
		r.Worst = OnTrack
	default:
		r.Worst = NoHealth
	}
	return r
}
