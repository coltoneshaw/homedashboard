package kit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func TestFailMapsErrorsToAnswers(t *testing.T) {
	t.Parallel()
	secret := errors.New("pq: password authentication failed for user homedashboard")
	tests := []struct {
		err    error
		status int
		detail string
	}{
		{home.Refused{Msg: "You already spun this week."}, http.StatusConflict, "You already spun this week."},
		{fmt.Errorf("goals: %w", home.ErrForbidden), http.StatusForbidden, "You cannot see or change this."},
		{fmt.Errorf("store: get person: %w", store.ErrNotFound), http.StatusNotFound, "Not found"},
		{store.ErrConflict, http.StatusConflict, "That name is already taken"},
		{store.ErrReferenced, http.StatusConflict, "Still in use"},
		{store.ErrInvalid, http.StatusUnprocessableEntity, "That value is not allowed."},
		{store.ErrInsufficientStars, http.StatusConflict, "Not enough stars yet"},
		{huma.Error422UnprocessableEntity("date must be a date, as YYYY-MM-DD"), http.StatusUnprocessableEntity, "date must be a date, as YYYY-MM-DD"},
		{kit.Refuse("The oven is on."), http.StatusConflict, "The oven is on."},
		{kit.Invalid("The same tile is on the board twice."), http.StatusUnprocessableEntity, "The same tile is on the board twice."},
		{kit.When(store.ErrConflict, store.ErrConflict, "That day already has a dinner."), http.StatusConflict, "That day already has a dinner."},
		{kit.TryLater("Too many searches. Try again in a moment."), http.StatusTooManyRequests, "Too many searches. Try again in a moment."},
		// Anything else is a 500 that says nothing about why.
		{secret, http.StatusInternalServerError, "internal error"},
		{fmt.Errorf("wrapped: %w", secret), http.StatusInternalServerError, "internal error"},
	}
	for _, tt := range tests {
		got := kit.Fail(t.Context(), slog.New(slog.DiscardHandler), tt.err)
		status, ok := errors.AsType[huma.StatusError](got)
		if !ok {
			t.Errorf("%v: fail returned %T", tt.err, got)
			continue
		}
		if status.GetStatus() != tt.status || !strings.Contains(got.Error(), tt.detail) {
			t.Errorf("%v: got %d %q, want %d %q", tt.err, status.GetStatus(), got.Error(), tt.status, tt.detail)
		}
		if strings.Contains(got.Error(), "password") {
			t.Errorf("the cause leaked: %q", got.Error())
		}
	}
}

// A reader who leaves is logged at debug; every other failure stays an
// error line.
func TestFailLogsOnlyAReaderWhoLeftAtDebug(t *testing.T) {
	t.Parallel()
	broke := errors.New("pq: connection refused")
	tests := []struct {
		name      string
		read      bool
		canceled  bool
		err       error
		wantLevel slog.Level
		wantLeft  bool
	}{
		{"read canceled by its client", true, true, fmt.Errorf("store: list: %w", context.Canceled), slog.LevelDebug, true},
		{"real error on a read with a live context", true, false, broke, slog.LevelError, false},
		{"real error on a read whose client then leaves", true, true, broke, slog.LevelError, false},
		{"canceled write", false, true, fmt.Errorf("store: save: %w", context.Canceled), slog.LevelError, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			ctx, audit := kit.WithAudit(ctx)
			audit.Read = tt.read
			if tt.canceled {
				cancel()
			}
			defer cancel()
			var out bytes.Buffer
			log := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))
			_ = kit.Fail(ctx, log, tt.err)
			if got := kit.ClientLeft(ctx, tt.err); got != tt.wantLeft {
				t.Errorf("ClientLeft = %v, want %v", got, tt.wantLeft)
			}
			if want := "level=" + tt.wantLevel.String(); !strings.Contains(out.String(), want) {
				t.Errorf("log %q has no %s", out.String(), want)
			}
		})
	}
}

func TestFailNeedsParentSaysParentNeededOnlyWhereAParentCouldStepIn(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		who  auth.Principal
		want string
	}{
		{"a wall with nobody", auth.Principal{Kind: auth.KindDevice}, kit.ParentNeeded},
		{"a kid by PIN", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid}, kit.ParentNeeded},
		{"a kid through the proxy", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleKid}, ""},
		{"a write token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeWrite}, ""},
		{"a read token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := auth.With(t.Context(), auth.Identity{Principal: tt.who})
			err := kit.Fail(ctx, slog.Default(), fmt.Errorf("goals: change: %w", kit.NeedsParent()))
			var m *huma.ErrorModel
			if !errors.As(err, &m) || m.Status != http.StatusForbidden || m.Type != tt.want || m.Detail != kit.NeedsParentSentence {
				t.Fatalf("got %#v", err)
			}
		})
	}
	if kit.CodeOf(kit.NeedsParent()) != kit.CodeForbidden {
		t.Error("the log still says forbidden")
	}
}

func TestRefuseAsCarriesItsTypeAndRefuseDoesNot(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		err  error
		want string
	}{
		{"typed", kit.RefuseAs("recipe_changed", "This recipe changed."), `"type":"recipe_changed"`},
		{"plain", kit.Refuse("The list is full."), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := kit.Fail(t.Context(), slog.New(slog.DiscardHandler), tt.err)
			model, ok := errors.AsType[*huma.ErrorModel](got)
			if !ok || model.Status != http.StatusConflict {
				t.Fatalf("got %T %v, want a 409 problem", got, got)
			}
			body, err := json.Marshal(model)
			if err != nil {
				t.Fatal(err)
			}
			var members map[string]any
			if err := json.Unmarshal(body, &members); err != nil {
				t.Fatal(err)
			}
			if tt.want == "" {
				if _, has := members["type"]; has {
					t.Errorf("a plain refusal has no type key, got %s", body)
				}
				return
			}
			if members["type"] != "recipe_changed" || !strings.Contains(string(body), tt.want) {
				t.Errorf("body = %s, want %s", body, tt.want)
			}
		})
	}
}

func TestTypedTryLaterAndUnavailableCarryTheirTypeAndStatus(t *testing.T) {
	t.Parallel()
	log := slog.New(slog.DiscardHandler)
	for _, tt := range []struct {
		name   string
		err    error
		status int
		retry  string
	}{
		{"busy", kit.TryLaterAs("thing_busy", "Wait.", 61*time.Second), http.StatusTooManyRequests, "61"},
		{"busy rounds up", kit.TryLaterAs("thing_busy", "Wait.", 1500*time.Millisecond), http.StatusTooManyRequests, "2"},
		{"down", kit.Unavailable("thing_down", "Not working.", outside.ErrUnreachable), http.StatusServiceUnavailable, ""},
		{"invalid", kit.InvalidAs("thing_empty", "Nothing there."), http.StatusUnprocessableEntity, ""},
		{"too large", kit.TooLargeAs("thing_long", "Too long."), http.StatusRequestEntityTooLarge, ""},
		{"missing", kit.MissingAs("thing_off", "Not set up."), http.StatusNotFound, ""},
		{"bad media", kit.BadMediaAs("thing_kind", "Not that kind."), http.StatusUnsupportedMediaType, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := kit.Fail(t.Context(), log, tt.err)
			model, ok := errors.AsType[*huma.ErrorModel](got)
			if !ok || model.Status != tt.status || !strings.HasPrefix(model.Type, "thing_") {
				t.Fatalf("got %#v, want a %d problem with a thing_ type", got, tt.status)
			}
			headers, hasHeaders := errors.AsType[huma.HeadersError](got)
			if tt.retry != "" && (!hasHeaders || headers.GetHeaders().Get("Retry-After") != tt.retry) {
				t.Errorf("Retry-After: %v, want %s", headers, tt.retry)
			}
			if code := kit.CodeOfStatus(tt.status); code == "" || code == kit.CodeInternal {
				t.Errorf("a %d is logged as %q", tt.status, code)
			}
		})
	}
}

// TestUnavailableKeepsItsCauseForTheLogAndNeverTheClient holds the 503's cause
// in the request's audit, with the code of a service that did not answer, and
// out of the answer.
func TestUnavailableKeepsItsCauseForTheLogAndNeverTheClient(t *testing.T) {
	t.Parallel()
	ctx, audit := kit.WithAudit(t.Context())
	cause := fmt.Errorf("speech: synthesize at http://10.1.2.3:5000: %w", outside.ErrUnreachable)
	got := kit.Fail(ctx, slog.New(slog.DiscardHandler), kit.Unavailable("thing_down", "Not working.", cause))
	model, ok := errors.AsType[*huma.ErrorModel](got)
	if !ok || model.Status != http.StatusServiceUnavailable || model.Type != "thing_down" || model.Detail != "Not working." {
		t.Fatalf("answer %#v", got)
	}
	body, err := json.Marshal(model)
	if err != nil || strings.Contains(string(body), "10.1.2.3") {
		t.Errorf("the client was sent %s (%v)", body, err)
	}
	if !errors.Is(audit.Err, outside.ErrUnreachable) || kit.CodeOf(audit.Err) != kit.CodeUpstreamUnreachable {
		t.Errorf("the log keeps %v with code %q", audit.Err, kit.CodeOf(audit.Err))
	}
}

func TestTypedHelpersRefuseATypeTheyMayNotSend(t *testing.T) {
	t.Parallel()
	for name, err := range map[string]error{
		"busy":      kit.TryLaterAs("Busy", "x", time.Second),
		"down":      kit.Unavailable(kit.ParentNeeded, "x", nil),
		"invalid":   kit.InvalidAs("Nothing", "x"),
		"too large": kit.TooLargeAs("too-long", "x"),
		"missing":   kit.MissingAs("Off", "x"),
		"bad media": kit.BadMediaAs("", "x"),
	} {
		got := kit.Fail(t.Context(), slog.New(slog.DiscardHandler), err)
		if model, ok := errors.AsType[*huma.ErrorModel](got); !ok || model.Status != http.StatusInternalServerError || model.Detail != "internal error" {
			t.Errorf("%s: got %#v, want a plain 500", name, got)
		}
	}
}

func TestRefuseAsRefusesATypeItMayNotSend(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, typ string }{
		{"the platform's parent_needed", kit.ParentNeeded},
		{"empty", ""},
		{"capitals", "Recipe_changed"},
		{"camel case", "recipeChanged"},
		{"a dash", "recipe-changed"},
		{"a space", "recipe changed"},
		{"a leading underscore", "_changed"},
		{"a double underscore", "recipe__changed"},
		{"a leading digit", "1_changed"},
		{"about:blank", "about:blank"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var logs bytes.Buffer
			log := slog.New(slog.NewTextHandler(&logs, nil))
			got := kit.Fail(t.Context(), log, kit.RefuseAs(tt.typ, "A sentence."))
			model, ok := errors.AsType[*huma.ErrorModel](got)
			if !ok || model.Status != http.StatusInternalServerError || model.Type == tt.typ && tt.typ != "" && tt.typ != "about:blank" {
				t.Fatalf("got %#v, want a plain 500", got)
			}
			if strings.Contains(model.Detail, "A sentence") || model.Detail != "internal error" {
				t.Errorf("detail = %q, want internal error", model.Detail)
			}
			out := logs.String()
			if !strings.Contains(out, "level=ERROR") || !strings.Contains(out, "fail_test.go:") {
				t.Errorf("log must be ERROR and name the caller: %s", out)
			}
		})
	}
}

// TestEveryRefuseAsInTheTreeUsesAGoodType reads the source of every package:
// a type given to RefuseAs is a fixed string, so it is checked here, by name
// when it is a constant.
func TestEveryRefuseAsInTheTreeUsesAGoodType(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	consts := map[string]string{}
	var calls []*ast.CallExpr
	var files []*ast.File
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		files = append(files, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				for i, name := range n.Names {
					if lit, ok := stringLit(n.Values, i); ok {
						consts[name.Name] = lit
					}
				}
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "RefuseAs" || sel.Sel.Name == "TryLaterAs" || sel.Sel.Name == "Unavailable") {
					calls = append(calls, n)
				}
			}
			return true
		})
	}
	seen := 0
	for _, c := range calls {
		pos := fset.Position(c.Pos())
		name := c.Fun.(*ast.SelectorExpr).Sel.Name
		if strings.HasSuffix(pos.Filename, "kit/fail.go") {
			continue
		}
		seen++
		var typ string
		switch a := c.Args[0].(type) {
		case *ast.BasicLit:
			typ, _ = strconv.Unquote(a.Value)
		case *ast.Ident:
			v, ok := consts[a.Name]
			if !ok {
				t.Errorf("%s: RefuseAs type %s is not a constant of the tree: give it a fixed string", pos, a.Name)
				continue
			}
			typ = v
		default:
			t.Errorf("%s: RefuseAs type must be a string or a constant", pos)
			continue
		}
		var logs bytes.Buffer
		err := kit.Fail(t.Context(), slog.New(slog.NewTextHandler(&logs, nil)), kit.RefuseAs(typ, "x"))
		if m, ok := errors.AsType[*huma.ErrorModel](err); !ok || m.Status != http.StatusConflict {
			t.Errorf("%s: %s(%q) is refused: %s", pos, name, typ, logs.String())
		}
	}
	if seen == 0 {
		t.Error("found no RefuseAs, TryLaterAs or Unavailable in the tree: the walk is broken")
	}
}

// stringLit is the i-th value of a declaration when it is a string literal.
func stringLit(values []ast.Expr, i int) (string, bool) {
	if i >= len(values) {
		return "", false
	}
	lit, ok := values[i].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

func TestFailRefusesAHandBuiltRefusalWithATypeItMayNotSend(t *testing.T) {
	t.Parallel()
	rows := make([]struct{ name, typ string }, 0, 3+len(kit.PlatformTypes))
	rows = append(rows,
		struct{ name, typ string }{"capitals", "Recipe_changed"},
		struct{ name, typ string }{"a dash", "recipe-changed"},
		struct{ name, typ string }{"a space", "recipe changed"},
	)
	for _, typ := range kit.PlatformTypes {
		rows = append(rows, struct{ name, typ string }{"the platform's " + typ, typ})
	}
	for _, tt := range rows {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var logs bytes.Buffer
			log := slog.New(slog.NewTextHandler(&logs, nil))
			got := kit.Fail(t.Context(), log, home.Refused{Msg: "A sentence.", Type: tt.typ})
			model, ok := errors.AsType[*huma.ErrorModel](got)
			if !ok || model.Status != http.StatusInternalServerError || model.Detail != "internal error" {
				t.Fatalf("got %#v, want a plain 500", got)
			}
			body, err := json.Marshal(model)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(body), tt.typ) || strings.Contains(string(body), "A sentence") {
				t.Errorf("body = %s, want neither the type nor the sentence", body)
			}
			out := logs.String()
			if !strings.Contains(out, "level=ERROR") || !strings.Contains(out, "type=") {
				t.Errorf("log must be ERROR and name the type: %s", out)
			}
		})
	}
}

// TestNoPackageBuildsARefusalWithATypeByHand reads every package outside kit:
// a typed refusal is kit.RefuseAs, never a home.Refused literal with a Type.
func TestNoPackageBuildsARefusalWithATypeByHand(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	literals := 0
	for _, root := range []string{"..", filepath.Join("..", "..", "cmd")} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(path, ".go") {
				return err
			}
			if filepath.Base(filepath.Dir(path)) == "kit" {
				return nil
			}
			f, perr := parser.ParseFile(fset, path, nil, 0)
			if perr != nil {
				return perr
			}
			inHome := f.Name.Name == "home"
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok || !isRefused(lit.Type, inHome) {
					return true
				}
				literals++
				for _, el := range lit.Elts {
					kv, isKV := el.(*ast.KeyValueExpr)
					if !isKV {
						t.Errorf("%s: home.Refused without field names", fset.Position(lit.Pos()))
						continue
					}
					if key, isIdent := kv.Key.(*ast.Ident); isIdent && key.Name == "Type" {
						t.Errorf("%s: home.Refused built with a Type: use kit.RefuseAs", fset.Position(lit.Pos()))
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if literals == 0 {
		t.Error("found no home.Refused literal in the tree: the walk is broken")
	}
}

// isRefused is whether a literal's type is home.Refused.
func isRefused(e ast.Expr, inHome bool) bool {
	switch e := e.(type) {
	case *ast.SelectorExpr:
		x, ok := e.X.(*ast.Ident)
		return ok && x.Name == "home" && e.Sel.Name == "Refused"
	case *ast.Ident:
		return inHome && e.Name == "Refused"
	}
	return false
}
