package home

import (
	"context"
	"encoding/json"
	"fmt"
)

// PushLiner is a service whose notices may go to a phone. A type of notice no
// service gives a line for never leaves the house.
type PushLiner interface {
	PushLines() []PushLine
}

// PushLine is what a phone is told of one type of notice: a fixed line, the
// same for every notice of the type. It is read on a lock screen by whoever is
// near the phone, so it never says who, where, when or how much. Each new one
// needs a security read (visibility.md, "What a phone says").
type PushLine struct {
	// Type is the notice's type, "module.name", in the module's own name.
	Type string
	// Line is 1 to 40 characters, with no digit and no "%".
	Line string
	// Module is the id of the module that declared it. The registry fills it in.
	Module string
}

// PushSettings are the keys a parent's choice of what goes to phones is kept
// under, in the module's own settings object.
type PushSettings struct {
	// Phone is each notice type's switch, by type. A type not in it is on.
	Phone map[string]bool `json:"phone"`
}

// LivePushLines is each type's line, by type, for the types that go to phones
// now: its module is on and no parent has switched the type off for phones.
// Settings that do not read as switches send nothing for that module.
func LivePushLines(ctx context.Context, d Deps) (map[string]string, error) {
	out := map[string]string{}
	if d.Src == nil || len(d.Src.PushLines) == 0 {
		return out, nil
	}
	switches, err := Switches(ctx, d)
	if err != nil {
		return nil, err
	}
	set := map[string]*PushSettings{}
	for _, l := range d.Src.PushLines {
		if !moduleOn(switches, l.Module) {
			continue
		}
		s, read := set[l.Module]
		if !read {
			raw, err := d.DB.ModuleSettings(ctx, l.Module)
			if err != nil {
				return nil, fmt.Errorf("home: push lines of %s: %w", l.Module, err)
			}
			s = &PushSettings{}
			if json.Unmarshal(raw, s) != nil {
				s = nil
			}
			set[l.Module] = s
		}
		if s == nil {
			continue
		}
		if on, chosen := s.Phone[l.Type]; !chosen || on {
			out[l.Type] = l.Line
		}
	}
	return out, nil
}
