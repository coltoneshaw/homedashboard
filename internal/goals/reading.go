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
// or in a container put away, on or before the day it is read for.
func isStopped(g *scoredGoal) bool {
	return !g.def.ScoreUntil.IsZero() && !g.def.ScoreUntil.After(g.asOf)
}

// givesTodosOn reports whether a goal gives to-dos for a day: it had not
// been closed or put away by then.
func givesTodosOn(g *scoredGoal, day dates.Date) bool {
	return g.def.ScoreUntil.IsZero() || g.def.ScoreUntil.After(day)
}

// scoreTracks has the kernel score every track of a goal as of a day. It is
// the only writer of kernel.
func scoreTracks(g *scoredGoal, asOf dates.Date) {
	g.asOf = asOf
	for _, t := range g.tracks {
		t.kernel = score.Score(g.def, t.trk, g.kSteps, t.kEntries, nil, nil, asOf)
	}
}

// reading is what one track says, decided by its goal's life first.
type reading struct {
	life life
	// facts are the numbers and lines a screen shows. Open, the kernel's.
	// Stopped, a repeating goal's own target and what was really done, and
	// for every kind no pace, running period, ask or catch-up.
	facts score.Facts
	// health is the chip's status, and what a roll-up counts.
	health score.Health
	// label and tone are the chip.
	label, tone string
	// counted reports whether a roll-up counts this track's health.
	counted bool
	// gentle is that it is worded as a goal that stands alone (03 section
	// 15.2): a roll-up counts its behind as one to pick up.
	gentle bool
}

// readTrack is a track's reading. past is that the goal is read as of a day
// before the real today, for the chip's words.
func readTrack(g *scoredGoal, t *scoredTrack, past bool) reading {
	r := reading{life: lifeOf(g), facts: t.kernel, counted: true}
	r.gentle = isGentle(t.kernel, g.def)
	if r.life == lifeOpen {
		r.health = t.kernel.Health
		r.label, r.tone = chip(t.kernel, g.def, past)
		return r
	}
	r.facts = stoppedFacts(g, t, t.kernel)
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

// readTracks is every track's reading, in order.
func readTracks(g *scoredGoal, past bool) []reading {
	out := make([]reading, len(g.tracks))
	for i, t := range g.tracks {
		out[i] = readTrack(g, t, past)
	}
	return out
}

// stoppedFacts is the facts of a goal that has stopped. The kernel cuts a
// period's target down to the days the goal lived, which is right for
// judging a goal that ended on a date and wrong for one stopped part way
// through a period: a repeating goal shows the target it asked for and what
// was really done. No stopped goal has a pace to keep, a running period, a
// next thing to do or a catch-up.
func stoppedFacts(g *scoredGoal, t *scoredTrack, f score.Facts) score.Facts {
	f.HasDue, f.DuePerMille, f.ShortPerMille = false, 0, 0
	f.Running = nil
	f.Ask = nil
	f.CatchUp = nil
	f.MissedLast = false
	if g.row.Frame != string(score.FrameRepeating) || t.row.TargetMilli == nil || !f.HasTarget {
		return f
	}
	target := *t.row.TargetMilli
	f.Of = target
	f.PerMille = 0
	if target > 0 {
		f.PerMille = int(min(max(int64(f.Done)*1000/int64(target), 0), 1000))
	}
	f.ReachedTarget = g.def.Direction == score.AtLeast && f.Done >= target
	return f
}
