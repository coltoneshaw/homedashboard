package goals

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The bounds of a pick.
const (
	// pickedMax is the most bytes a pick may have as JSON; the column holds
	// a little more, for its stored form.
	pickedMax = 4096
	// pickValueMax is the most characters one picked value may have.
	pickValueMax = 120
)

// registerSourceRoutes registers what the new-goal form asks of an offered
// type: the choices of one of its fields, and what the module says of a pick.
func (s *Service) registerSourceRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-goal-type-choices", http.MethodGet, "/goal-types/{key}/fields/{field}/choices",
		"What a field of an offered type can be set to", tag, auth.CapParent,
		kit.Describe("The choices of one field of a type a module offers, as that module shows them to the "+
			"reader. A built-in type, a field that is a switch or not there, and a type whose module is off "+
			"are not found.")), s.listGoalTypeChoices)
	huma.Register(api, kit.Op("check-goal-type", http.MethodPost, "/goal-types/{key}/check",
		"What a module says of a pick", tag, auth.CapParent,
		kit.Describe("Asks the module that offers a type whether what was picked can be read, from which day, "+
			"a target to copy into the form, and where the number is kept up. It reads and changes nothing."),
		kit.Status(http.StatusOK), kit.Quiet("it reads and changes nothing")), s.checkGoalType)
}

type choicesInput struct {
	Key   string `path:"key" maxLength:"63" doc:"The offered type's key."`
	Field string `path:"field" maxLength:"63" doc:"The field's key."`
}

type choicesOutput struct {
	Body wire.GoalChoiceList
}

// errNoChoices is the one answer for every choice list that is not there.
var errNoChoices = kit.Missing("That choice list is not there.")

func (s *Service) listGoalTypeChoices(ctx context.Context, in *choicesInput) (*choicesOutput, error) {
	offer, ok, err := s.liveOffer(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if !ok {
		return nil, kit.Fail(ctx, s.deps.Log, errNoChoices)
	}
	i := slices.IndexFunc(offer.Fields, func(f home.GoalField) bool { return f.Key == in.Field })
	if i < 0 || offer.Fields[i].Kind == home.GoalFieldSwitch {
		return nil, kit.Fail(ctx, s.deps.Log, errNoChoices)
	}
	// The module asks what the reader may see itself, from the request's ctx.
	choices, err := offer.Fields[i].Choices(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: choices of %s: %w", in.Key, err))
	}
	out := wire.GoalChoiceList{Choices: make([]wire.GoalChoice, 0, len(choices))}
	for _, c := range choices {
		out.Choices = append(out.Choices, wire.GoalChoice{Value: c.Value, Label: c.Label, Group: c.Group, Thing: c.Thing})
	}
	return &choicesOutput{Body: out}, nil
}

type checkInput struct {
	Key  string `path:"key" maxLength:"63" doc:"The offered type's key."`
	Body wire.GoalSourcePick
}

type checkOutput struct {
	Body wire.GoalSourceCheck
}

func (s *Service) checkGoalType(ctx context.Context, in *checkInput) (*checkOutput, error) {
	offer, ok, err := s.liveOffer(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Missing("There is no goal of that type."))
	}
	picked, err := checkPick(ctx, offer, in.Body.Picked)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	said, err := s.askAboutPick(ctx, offer, picked)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &checkOutput{Body: presentPickSaid(said)}, nil
}

// pickSaid is what the offering module says of a pick.
type pickSaid struct {
	state, detail      string
	since              dates.Date // zero for no limit
	suggest            quantity.Quantity
	hasSuggest         bool
	openLabel, openURL string
}

// askAboutPick is what the offering module says of a pick. A function the
// offer leaves out answers its zero: all is well, no limit, no suggestion,
// nowhere to go.
func (s *Service) askAboutPick(ctx context.Context, offer home.GoalOffer, picked home.GoalPicked) (pickSaid, error) {
	out := pickSaid{state: home.GoalSourceOK}
	if offer.Check != nil {
		state, err := offer.Check(ctx, picked)
		if err != nil {
			return out, fmt.Errorf("goals: check %s: %w", offer.Key, err)
		}
		if rank(state.State) < 1 {
			return out, fmt.Errorf("goals: check %s: %w: the state %q", offer.Key, errBadAnswer, state.State)
		}
		out.state, out.detail = state.State, cut(state.Detail, stateDetailMax)
	}
	if offer.Since != nil {
		since, err := offer.Since(ctx, picked)
		if err != nil {
			return out, fmt.Errorf("goals: since of %s: %w", offer.Key, err)
		}
		out.since = since
	}
	if offer.Suggest != nil {
		q, ok, err := offer.Suggest(ctx, picked)
		if err != nil {
			return out, fmt.Errorf("goals: suggest for %s: %w", offer.Key, err)
		}
		out.suggest, out.hasSuggest = q, ok
	}
	if offer.Open != nil {
		out.openLabel, out.openURL = offer.Open(picked)
	}
	return out, nil
}

// checkPick cleans a pick and holds it to the offer's fields: each key is a
// field, each required field has a value, a field of one has one, a switch
// is on or off, and every value is one of the field's choices as the module
// shows them to the reader. It answers the pick as it is to be kept.
func checkPick(ctx context.Context, offer home.GoalOffer, picked wire.GoalPicked) (home.GoalPicked, error) {
	if b, err := json.Marshal(picked); err != nil || len(b) > pickedMax {
		return nil, kit.Invalid("That is too much to pick.")
	}
	out := home.GoalPicked{}
	for key := range picked {
		if !slices.ContainsFunc(offer.Fields, func(f home.GoalField) bool { return f.Key == key }) {
			return nil, kit.Invalid("That goal type has no such field.")
		}
	}
	for _, f := range offer.Fields {
		values, err := cleanValues(picked[f.Key])
		if err != nil {
			return nil, err
		}
		switch {
		case len(values) == 0 && f.Required:
			return nil, kit.Invalid("Pick " + f.Label + ".")
		case len(values) == 0:
			continue
		case f.Kind == home.GoalFieldSwitch:
			if len(values) != 1 || (values[0] != "true" && values[0] != "false") {
				return nil, kit.Invalid("Turn " + f.Label + " on or off.")
			}
		case f.Kind == home.GoalFieldOne && len(values) > 1:
			return nil, kit.Invalid("Pick one " + f.Label + ".")
		default:
			choices, err := f.Choices(ctx)
			if err != nil {
				return nil, fmt.Errorf("goals: choices of %s: %w", offer.Key, err)
			}
			for _, v := range values {
				if !slices.ContainsFunc(choices, func(c home.GoalChoice) bool { return c.Value == v }) {
					return nil, kit.Invalid("That is not one of the choices for " + f.Label + ".")
				}
			}
		}
		out[f.Key] = values
	}
	return out, nil
}

// cleanValues is picked values without control or direction marks, trimmed,
// each once, in the order given. An empty or long value is refused.
func cleanValues(values []string) ([]string, error) {
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = cleanText(v)
		switch {
		case v == "" || utf8.RuneCountInString(v) > pickValueMax:
			return nil, kit.Invalid("A picked value is empty or too long.")
		case !slices.Contains(out, v):
			out = append(out, v)
		}
	}
	return out, nil
}

// cleanText is free text without control or direction marks, NUL or broken
// bytes, trimmed: what a length or a uniqueness rule is then held to.
func cleanText(v string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, v))
}
