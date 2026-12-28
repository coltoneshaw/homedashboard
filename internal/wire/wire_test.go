package wire_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// quotedWord matches a member of a string union ('a') or of a number union (5, -1).
var quotedWord = regexp.MustCompile(`'([^']*)'|(-?\b\d+\b)`)

// TestEnumTagsAgree reads every struct field in this package and checks that
// an `enum` tag (what huma validates and documents) and its `tstype` tag (the
// TypeScript union) list the same words. They are written by hand, side by
// side, and nothing else would notice one drifting from the other.
//
// A union may also allow the empty string, for a placeholder row whose enum
// fields are blank.
func TestEnumTagsAgree(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, 0) //nolint:staticcheck // SA1019: one directory, no build tags; go/packages would be a new dependency
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				ts, ok := n.(*ast.TypeSpec)
				if !ok {
					return true
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					return true
				}
				for _, f := range st.Fields.List {
					if f.Tag == nil || len(f.Names) == 0 {
						continue
					}
					raw, err := strconv.Unquote(f.Tag.Value)
					if err != nil {
						t.Errorf("%s.%s: unreadable tag: %v", ts.Name.Name, f.Names[0].Name, err)
						continue
					}
					tag := reflect.StructTag(raw)
					enum, hasEnum := tag.Lookup("enum")
					union, hasUnion := tag.Lookup("tstype")
					if !hasEnum {
						continue
					}
					where := ts.Name.Name + "." + f.Names[0].Name
					if !hasUnion {
						t.Errorf("%s has an enum tag and no tstype tag", where)
						continue
					}
					want := strings.Split(enum, ",")
					var got []string
					for _, m := range quotedWord.FindAllStringSubmatch(union, -1) {
						if m[1] != "" {
							got = append(got, m[1])
						} else if m[2] != "" {
							got = append(got, m[2])
						}
					}
					slices.Sort(want)
					slices.Sort(got)
					if !slices.Equal(want, got) {
						t.Errorf("%s: enum %v and tstype %v disagree", where, want, got)
					}
					checked++
				}
				return true
			})
		}
	}
	if checked == 0 {
		t.Fatal("found no enum fields; the test is reading the wrong directory")
	}
}

// TestFoundationTypesHaveSchemas builds the OpenAPI schema of every Foundation
// wire type. huma panics on a tag it cannot apply (a `minimum` on a string, a
// malformed `pattern`), and until a handler registers the type nothing else
// would run that code.
func TestFoundationTypesHaveSchemas(t *testing.T) {
	t.Parallel()
	types := []any{
		wire.Health{},
		wire.LiveHello{},
		wire.LiveChange{},
		wire.LivePing{},
		wire.Integration{},
		wire.IntegrationList{},
		wire.ConnectionStateList{},
		wire.ConnectionState{},
		wire.IntegrationField{},
		wire.IntegrationInput{},
		wire.IntegrationAccount{},
		wire.IntegrationAuthorizeInput{},
		wire.IntegrationChoice{},
		wire.IntegrationChoiceList{},
		wire.LogEntry{},
		wire.LogActor{},
		wire.LogCall{},
		wire.LogList{},
		wire.IntegrationAuthorize{},
		wire.Session{},
		wire.EnrollDevice{},
		wire.StartPinSession{},
		wire.StartFaceSession{},
		wire.Settings{},
		wire.PlusActions{},
		wire.PlusAction{},
		wire.Board{},
		wire.BoardItem{},
		wire.BoardInput{},
		wire.Module{},
		wire.ModuleList{},
		wire.ModuleInput{},
		wire.ModuleSettings{},
		wire.Notice{},
		wire.NoticeList{},
		wire.NoticeInput{},
		wire.SettingsInput{},
		wire.Person{},
		wire.PersonList{},
		wire.PersonDetail{},
		wire.PersonDetailList{},
		wire.PersonInput{},
		wire.SetPin{},
		wire.Pillar{},
		wire.PillarList{},
		wire.Device{},
		wire.DeviceList{},
		wire.DeviceInput{},
		wire.DeviceCreated{},
		wire.ApiToken{},
		wire.ApiTokenList{},
		wire.ApiTokenInput{},
		wire.ApiTokenCreated{},
		wire.Todo{},
		wire.TodoList{},
		wire.TodoResult{},
		wire.StarLight{},
		wire.StarBank{},
		wire.GoalUnit{},
		wire.GoalPace{},
		wire.GoalRunning{},
		wire.GoalStreak{},
		wire.GoalMark{},
		wire.GoalCatchUp{},
		wire.GoalRecord{},
		wire.GoalAsk{},
		wire.GoalCell{},
		wire.GoalPoint{},
		wire.GoalAmounts{},
		wire.GoalTrackCan{},
		wire.GoalTrack{},
		wire.GoalCan{},
		wire.GoalContainerRef{},
		wire.Goal{},
		wire.GoalStep{},
		wire.GoalPerson{},
		wire.GoalNeighbor{},
		wire.GoalDetail{},
		wire.GoalList{},
		wire.GoalType{},
		wire.GoalTypeList{},
		wire.GoalNew{},
		wire.GoalStepNew{},
		wire.GoalChange{},
		wire.GoalStepSet{},
		wire.GoalHealthCounts{},
		wire.GoalRollupPart{},
		wire.GoalRollup{},
		wire.GoalContainer{},
		wire.GoalContainerList{},
		wire.GoalContainerDetail{},
		wire.GoalEntry{},
		wire.GoalEntryList{},
		wire.GoalTypeField{},
		wire.GoalChoice{},
		wire.GoalChoiceList{},
		wire.GoalSourcePick{},
		wire.GoalSourceCheck{},
		wire.GoalSourceState{},
		wire.GoalSkip{},
		wire.OutputList{},
		wire.Output{},
		wire.OutputField{},
		wire.OutputAsk{},
		wire.OutputReadList{},
		wire.OutputAnswer{},
		wire.OutputStatus{},
		wire.GoalSkipList{},
		wire.GoalSkipInput{},
		wire.GoalYear{},
		wire.GoalYearMark{},
		wire.GoalLostStreak{},
	}
	registry := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	for _, v := range types {
		typ := reflect.TypeOf(v)
		t.Run(typ.Name(), func(t *testing.T) {
			if s := registry.Schema(typ, true, typ.Name()); s == nil {
				t.Fatal("no schema")
			}
		})
	}

	// Validation as a request would meet it, on the body with the most rules.
	schema := registry.Schema(reflect.TypeFor[wire.PersonInput](), false, "PersonInput")
	valid := map[string]any{
		"name": "Ada", "initial": "A", "color": "#7b5cd6", "role": "kid",
		"birthday": "2016-04-02", "sortOrder": 3, "active": true,
	}
	bad := map[string]map[string]any{
		"an empty name":         {"name": ""},
		"a three-letter mark":   {"initial": "ADA"},
		"an upper-case color":   {"color": "#7B5CD6"},
		"an unknown role":       {"role": "guest"},
		"a birthday not a date": {"birthday": "April 2nd"},
		"a negative sort order": {"sortOrder": -1},
	}
	validate := func(body map[string]any) []error {
		res := &huma.ValidateResult{}
		huma.Validate(registry, schema, huma.NewPathBuffer(nil, 0), huma.ModeWriteToServer, body, res)
		return res.Errors
	}
	if errs := validate(valid); len(errs) != 0 {
		t.Fatalf("a valid person was refused: %v", errs)
	}
	for name, change := range bad {
		t.Run(name, func(t *testing.T) {
			body := map[string]any{}
			for k, v := range valid {
				body[k] = v
			}
			for k, v := range change {
				body[k] = v
			}
			if errs := validate(body); len(errs) == 0 {
				t.Fatal("should have been refused")
			}
		})
	}
}

// TestEmbeddedStructsExtend reads every struct in this package and fails when
// one embeds another type without `tstype:",extends"`. encoding/json flattens
// an embedded struct, but tygo writes a field named after the type unless it
// is told to extend, so wire.ts would disagree with the API.
func TestEmbeddedStructsExtend(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool { //nolint:staticcheck // SA1019: one directory, no build tags; go/packages would be a new dependency
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				ts, ok := n.(*ast.TypeSpec)
				if !ok {
					return true
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					return true
				}
				for _, f := range st.Fields.List {
					if len(f.Names) > 0 {
						continue
					}
					tag := ""
					if f.Tag != nil {
						tag, _ = strconv.Unquote(f.Tag.Value)
					}
					if reflect.StructTag(tag).Get("tstype") != ",extends" {
						t.Errorf("%s embeds a type without `tstype:\",extends\"` (%s)", ts.Name.Name, fset.Position(f.Pos()))
					}
				}
				return true
			})
		}
	}
}
