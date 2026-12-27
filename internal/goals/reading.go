package goals

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// What a goal says comes from its state before its score. This file is the
// one place that reads what the kernel said about a track (scoredTrack.kernel)
// and the one place that decides a goal's state; every reader, from a tile to
// a roll-up to the to-do source, takes a track's reading from readTrack. A
// test (reading_test.go) refuses any other file that reads kernel.
//
//	state     chip                  lines                 roll-up health
//	open      the kernel's          the kernel's          the kernel's
//	closed    Reached, Not reached, own target and done;  reached on track,
//	          none when dropped     no pace, running,     the rest none
//	          or replaced           ask or catch-up
//	put away  Put away, quiet       as closed             not counted
//
// A goal opened again has no outcome and no end, so it reads as open, exactly
// as it did before it was closed.

// life is where a goal is in its life.
type life int

// The lives a goal can have.
const (
	lifeOpen    life = iota // running and scored by the kernel
	lifeClosed              // closed with an outcome
	lifePutAway             // in a container put away on or before the day read, with no outcome
)

// lifeOf is a goal's life: closed once it has an outcome, put away when its
// container was put away on or before the day it is read for, and open
// otherwise.
func lifeOf(g *scoredGoal) life {
	switch {
	case g.row.Outcome != "":
		return lifeClosed
	case isStopped(g):
		return lifePutAway
	default:
		return lifeOpen
	}
}

// isStopped reports whether a goal is no longer scored as it runs: closed,
// or in a container put away, on or before the day it is read for. A paused
// goal is scored as of its last read but has not stopped: it reads as open.
func isStopped(g *scoredGoal) bool {
	return !g.stoppedOn.IsZero() && !g.stoppedOn.After(g.asOf)
}

// givesTodosOn reports whether a goal gives to-dos for a day: it is not
// paused, and it had not been closed or put away by then.
func givesTodosOn(g *scoredGoal, day dates.Date) bool {
	return !g.halted() && (g.stoppedOn.IsZero() || g.stoppedOn.After(day))
}

// scoreTracks has the kernel score every track of a goal as of a day. It is
// the only writer of kernel.
func scoreTracks(g *scoredGoal, asOf dates.Date) {
	g.asOf = asOf
	for _, t := range g.tracks {
		t.kernel = score.Score(g.def, t.trk, g.kSteps, t.kEntries, t.kRevs, t.allSkips(), asOf)
	}
}

// nextWeek is the ask of the week after the one a goal is scored in, scored
// as of its Monday with what is logged by now: the zero facts when the goal
// gives no to-dos then, or nothing falls due inside that week.
func nextWeek(g *scoredGoal, t *scoredTrack) score.Facts {
	monday := g.asOf.Monday().AddDays(7)
	if !givesTodosOn(g, monday) {
		return score.Facts{}
	}
	a := score.Score(g.def, t.trk, g.kSteps, t.kEntries, t.kRevs, t.allSkips(), monday).Ask
	if a == nil || !a.By.Between(monday, monday.AddDays(6)) {
		return score.Facts{}
	}
	return score.Facts{Ask: a}
}

// reading is what one track says, decided by its goal's life first.
type reading struct {
	life life
	// facts are the numbers and lines a screen shows: the kernel's, and
	// stopped, with no pace, running period, ask or catch-up.
	facts score.Facts
	// health is the chip's status, and what a roll-up counts.
	health score.Health
	// label and tone are the chip.
	label, tone string
	// counted reports whether a roll-up counts this track's health.
	counted bool
	// paused is that the goal's source is paused: the chip says so, and a
	// roll-up counts the track as paused and in no other group.
	paused bool
	// gone is that what the goal's source was picked from is gone: the chip
	// says so, and a roll-up counts the track as gone and in no other group.
	gone bool
	// gentle is that it is worded as a goal that stands alone (03 section
	// 15.2): a roll-up counts its behind as one to pick up.
	gentle bool
}

// readTrack is a track's reading. past is that the goal is read as of a day
// before the real today, for the chip's words.
func readTrack(g *scoredGoal, t *scoredTrack, past bool) reading {
	r := reading{life: lifeOf(g), facts: t.kernel, counted: true}
	r.gentle = isGentle(t.kernel, g.def)
	if r.life == lifeOpen && g.ownerless {
		r.health, r.label, r.tone = score.NoHealth, endedLabel(g), toneQuiet
		r.counted = false
		r.facts.Health = r.health
		return r
	}
	if r.life == lifeOpen && g.halted() {
		r.health, r.label, r.tone = score.NoHealth, pausedLabel(g), toneQuiet
		r.counted, r.paused = false, true
		r.facts.Health = r.health
		return r
	}
	if r.life == lifeOpen && g.gone {
		r.health, r.label, r.tone = score.NoHealth, "No longer there", toneQuiet
		r.counted, r.gone = false, true
		r.facts.Health = r.health
		return r
	}
	if r.life == lifeOpen && g.unread {
		r.health, r.label, r.tone = score.NoHealth, unreadLabel(g), toneQuiet
		r.counted = false
		r.facts.Health = r.health
		return r
	}
	if r.life == lifeOpen {
		r.health = t.kernel.Health
		r.label, r.tone = chip(t.kernel, g.def, past)
		return r
	}
	r.facts = stoppedFacts(g, t.kernel)
	switch {
	case g.row.Outcome == "reached":
		r.health, r.label, r.tone = score.OnTrack, "Reached", toneGood
	case g.row.Outcome == "missed":
		r.health, r.label, r.tone = score.NoHealth, "Not reached", toneQuiet
	case r.life == lifeClosed: // dropped or replaced
		r.health, r.label, r.tone = score.NoHealth, "", toneQuiet
	default: // put away
		r.health, r.label, r.tone = score.NoHealth, "Put away", toneQuiet
		r.counted = false
	}
	r.facts.Health = r.health
	return r
}

// unreadLabel is an unread goal's chip: the day of its last good read, or
// that it was never read. It cannot be judged meanwhile, so it has no pace.
func unreadLabel(g *scoredGoal) string {
	if g.unreadSince.IsZero() {
		return "Not read yet"
	}
	return "Not read since " + g.unreadSince.Short()
}

// pausedLabel is the chip of a paused goal: the day a parent paused it,
// which wins over a module switched off or numbers that lag, or the bare
// word for those.
func pausedLabel(g *scoredGoal) string {
	if g.held {
		return "Paused since " + g.row.PausedOn.Short()
	}
	return "Paused"
}

// endedLabel is the chip of a goal whose every owner has left: the day the
// last one left, or no day while they are inactive but not yet taken off.
func endedLabel(g *scoredGoal) string {
	if on := endedOn(g); !on.IsZero() {
		return "Ended " + on.Short()
	}
	return "Ended"
}

// readTracks is every track's reading, in order.
func readTracks(g *scoredGoal, past bool) []reading {
	out := make([]reading, len(g.tracks))
	for i, t := range g.tracks {
		out[i] = readTrack(g, t, past)
	}
	return out
}

// stoppedFacts is the facts of a goal that has stopped: the kernel's
// numbers, which keep a repeating goal's own target in the period it
// stopped in, with no pace to keep, running period, next thing to do or
// catch-up. A repeating goal never reaches its target by itself, so a
// stopped one says whether the period it stopped in did.
func stoppedFacts(g *scoredGoal, f score.Facts) score.Facts {
	f.HasDue, f.DuePerMille, f.ShortPerMille = false, 0, 0
	f.Running = nil
	f.Ask = nil
	f.CatchUp = nil
	f.MissedLast = false
	if g.def.Frame == score.FrameRepeating && f.HasTarget {
		f.ReachedTarget = g.def.Direction == score.AtLeast && f.Done >= f.Of
	}
	return f
}
