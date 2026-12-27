package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerOutputs wires what modules give for tiles to follow.
func (s *Server) registerOutputs(api huma.API) {
	huma.Register(api, kit.Op("list-outputs", http.MethodGet, "/outputs", "The numbers a tile can follow", "Outputs",
		auth.CapWall,
		kit.Describe("What this reader may pick for a tile, each with its fields' choices already cut down to what "+
			"this reader may see. An output of a module that is off is left out, and so is one whose outside system "+
			"is not connected. One only a parent may read is sent to a parent alone. A person may arrange their own "+
			"page, so this is not for parents only.")),
		s.listOutputs)
}

type outputListOutput struct {
	Body wire.OutputList
}

func (s *Server) listOutputs(ctx context.Context, _ *struct{}) (*outputListOutput, error) {
	out, err := s.outputList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, fmt.Errorf("httpapi: list outputs: %w", err))
	}
	return &outputListOutput{Body: out}, nil
}

func (s *Server) outputList(ctx context.Context) (wire.OutputList, error) {
	out := wire.OutputList{Outputs: []wire.Output{}}
	d := s.mods.Deps()
	live, err := home.LiveOutputs(ctx, d)
	if err != nil {
		return out, err
	}
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return out, err
	}
	var states map[string]string
	if slices.ContainsFunc(live, func(o home.Output) bool { return len(o.Integrations) > 0 }) {
		if states, err = kit.IntegrationStates(ctx, d); err != nil {
			return out, err
		}
	}
	for i := range live {
		o := &live[i]
		if o.ParentsOnly && !sight.Parent() {
			continue
		}
		// A tile nobody could fill is a dead end, as a goal type is.
		if !anyIntegrationConnected(o.Integrations, states) {
			continue
		}
		fields, err := s.outputFields(ctx, d, sight, o)
		if err != nil {
			return out, err
		}
		out.Outputs = append(out.Outputs, toWireOutput(o, fields))
	}
	return out, nil
}

// anyIntegrationConnected says whether an output can be read now: its
// numbers are the module's own, or one of the systems they may come from is
// connected.
func anyIntegrationConnected(integrations []string, states map[string]string) bool {
	if len(integrations) == 0 {
		return true
	}
	return slices.ContainsFunc(integrations, func(key string) bool { return states[key] == kit.IntegrationConnected })
}

// outputFields is an output's fields with the choices this reader may pick.
// The module cuts its choices to the reader already; the platform asks again
// about each choice that names a thing, so a module's slip shows nobody what
// is hidden from them.
func (s *Server) outputFields(ctx context.Context, d home.Deps, sight kit.Sight, o *home.Output) ([]wire.OutputField, error) {
	fields := make([]wire.OutputField, 0, len(o.Fields))
	var things map[string]home.Thing
	for i := range o.Fields {
		f := &o.Fields[i]
		field := wire.OutputField{Key: f.Key, Label: f.Label, Help: f.Help, Kind: f.Kind, IsRequired: f.Required, Choices: []wire.GoalChoice{}}
		if f.Choices == nil {
			fields = append(fields, field)
			continue
		}
		choices, err := f.Choices(ctx)
		if err != nil {
			return nil, fmt.Errorf("httpapi: %s choices for %s: %w", o.Key, f.Key, err)
		}
		if things == nil && !sight.Parent() && slices.ContainsFunc(choices, func(c home.GoalChoice) bool { return c.Thing != "" }) {
			if things, err = kit.ThingsOf(ctx, d, o.Module); err != nil {
				return nil, err
			}
		}
		for _, c := range choices {
			if c.Thing != "" && !sight.Parent() {
				ok, err := seesThing(sight, things, c.Thing)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
			}
			field.Choices = append(field.Choices, wire.GoalChoice{Value: c.Value, Label: c.Label, Group: c.Group, Thing: c.Thing})
		}
		fields = append(fields, field)
	}
	return fields, nil
}

// seesThing says whether sight may see the thing id: it must be listed, and
// its chain, walked up through each thing's parent, must pass with the open
// default of the thing itself.
func seesThing(sight kit.Sight, things map[string]home.Thing, id string) (bool, error) {
	chain := thingChain(things, id)
	if !kit.Listed(things, chain) {
		return false, nil
	}
	if err := sight.Prepare(chain); err != nil {
		return false, err
	}
	return sight.Can(things[id].Open, chain...), nil
}

// thingChain is id and then each thing it is in, nearest first. It stops at
// an id not listed, or at a loop, and Listed then refuses the chain.
func thingChain(things map[string]home.Thing, id string) []string {
	chain := []string{id}
	for t, ok := things[id]; ok && t.Parent != ""; t, ok = things[t.Parent] {
		if slices.Contains(chain, t.Parent) {
			break
		}
		chain = append(chain, t.Parent)
	}
	return chain
}

// toWireOutput is an output as the picker shows it.
func toWireOutput(o *home.Output, fields []wire.OutputField) wire.Output {
	out := wire.Output{
		Key: o.Key, Module: o.Module, Label: o.Label, Blurb: o.Blurb, Kind: o.Kind,
		For: slices.Clone(o.For), IsParentsOnly: o.ParentsOnly, Fields: fields,
		Unit: wire.GoalUnit{
			Kind: o.Unit.Kind, Label: o.Unit.Label, Decimals: o.Unit.Decimals, StepMilli: o.Unit.Step.Reveal(),
		},
		Shape: o.Shape, Windows: []string{},
	}
	if o.Shape == home.GoalShapeTotal {
		out.Windows = slices.Clone(home.OutputWindows)
	}
	return out
}
