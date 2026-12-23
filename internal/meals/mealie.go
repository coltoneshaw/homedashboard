package meals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Mealie (https://mealie.io) is where the family's recipes are kept and
// edited. The dashboard reads them, never writes. What is asked of it
// (Mealie v3), all with the API token as a bearer:
//
//	GET {address}/api/users/self             the check: needs the token
//	GET {address}/api/recipes?page&perPage   every recipe, as id, slug, name and updatedAt
//	GET {address}/api/recipes/{slug}         one recipe whole
//
// The token acts as the Mealie user who made it, so it should belong to a
// user who can only read.
const (
	// MealieKey names the integration in the environment, the database and
	// the log: INTEGRATION_MEALIE_API_TOKEN is its token.
	MealieKey = "mealie"
	// StandInAddress is the address the Mealie field defaults to when the
	// server was started with MOCK_MEALIE_URL: the app reroutes it there.
	StandInAddress = "http://mealie.stand-in"
	// StandInToken is the made-up token the stand-in Mealie takes, used in
	// place of the real one.
	StandInToken = "mock-mealie-token" //nolint:gosec // G101: made up, and the only one the stand-in takes

	mealieSyncEvery = 15 * time.Minute
	// listPage is how many recipes one page of the list asks for, and
	// maxPages stops a list that never ends.
	listPage = 100
	maxPages = 20
)

// StandIn is how the platform reroutes Mealie to its stand-in. A parent types
// the address; the stand-in is what it defaults to, and the token is made up,
// so the real one is never sent to it.
var StandIn = home.StandIn{
	Key: MealieKey, Name: "Mealie", Made: "recipes", Variable: "MOCK_MEALIE_URL",
	Secrets: map[string]string{"API_TOKEN": StandInToken},
	Routes:  []home.StandInRoute{{From: StandInAddress}},
}

// Integrations is the outside system the module reads.
func (s *Service) Integrations() []home.Integration {
	address := home.Field{
		Key: "address", Label: "Mealie address", Required: true, Address: true,
		Help: "Where the server reaches Mealie, such as http://mealie:9000. Only you can set it: the server will call it.",
	}
	if s.deps.Outside.Rerouted(StandInAddress) {
		address.Default = StandInAddress
	}
	return []home.Integration{{
		Key:    MealieKey,
		Name:   "Mealie",
		Detail: "The family's recipes, read from Mealie every 15 minutes.",
		Secrets: []home.Secret{{
			Name: "API_TOKEN", Label: "API token",
			Help: "An API token of a Mealie user who can only read. Make the key as a Mealie user in the household that has the recipes.",
		}},
		StandIn: &StandIn,
		Fields: []home.Field{
			address,
			{
				Key: "publicUrl", Label: "Mealie link address", Link: true,
				Help: "Where a browser reaches Mealie, such as https://mealie.example.com. Parents get a link to each recipe there. Leave empty for no link.",
			},
		},
		Check: func(ctx context.Context, conn *outside.Conn) error {
			root, err := mealieBase(conn)
			if err != nil {
				return err
			}
			if _, err := readSelf(ctx, conn, root); err != nil {
				return fmt.Errorf("meals: check mealie: %w", err)
			}
			return nil
		},
		Hint: s.hint,
		Sync: &home.Sync{Every: mealieSyncEvery, Run: s.pull},
	}}
}

// mealieBase is the address a parent gave, made safe to call: an http or
// https address with a host and nothing that could change where a call goes.
// The error is for the log.
func mealieBase(conn *outside.Conn) (string, error) {
	raw := publicBase(conn.Setting("address"))
	if raw == "" {
		return "", fmt.Errorf("meals: the mealie address is not an http or https address: %w", outside.ErrNotConfigured)
	}
	return raw, nil
}

// mealieCall is a GET with the token. A redirect stays on the host the parent
// typed, since the token is in a header that a redirect would carry away.
func mealieCall(conn *outside.Conn, root, path string) outside.Call {
	return outside.Call{
		URL:      root + "/api" + path,
		Bearer:   conn.Secret("API_TOKEN"),
		Redact:   []outside.Secret{conn.Secret("API_TOKEN")},
		SameHost: true,
	}
}

// refused says a token Mealie turned away, in the words Admin has for a
// connection that has to be made again.
func refused(err error) error {
	if errors.Is(err, outside.ErrRefused) {
		return fmt.Errorf("%w: %w", err, outside.ErrRevoked)
	}
	return err
}

// groupState is the worker_state row that keeps the household's group slug in
// Mealie between runs: a recipe's page is under it.
const groupState = "meals-mealie"

type groupData struct {
	GroupSlug string `json:"groupSlug"`
}

// readSelf asks Mealie who the token is, and answers the slug of the group
// that user belongs to ("" if Mealie did not say).
func readSelf(ctx context.Context, conn *outside.Conn, root string) (string, error) {
	var self struct {
		GroupSlug string `json:"groupSlug"`
	}
	if err := conn.JSON(ctx, mealieCall(conn, root, "/users/self"), &self); err != nil {
		return "", refused(err)
	}
	return strings.TrimSpace(self.GroupSlug), nil
}

// groupSlug is the group slug the last run kept, or "" before one has.
func (s *Service) groupSlug(ctx context.Context) (string, error) {
	ws, err := s.deps.DB.WorkerStateGet(ctx, groupState)
	if errors.Is(err, store.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("meals: read group slug: %w", err)
	}
	var d groupData
	if err := json.Unmarshal(ws.Data, &d); err != nil {
		return "", nil //nolint:nilerr // unreadable: no link until the next run keeps it again
	}
	return d.GroupSlug, nil
}

// listed is one row of Mealie's recipe list.
type listed struct {
	ID        string  `json:"id"`
	Slug      string  `json:"slug"`
	Name      string  `json:"name"`
	UpdatedAt string  `json:"updatedAt"`
	Image     *string `json:"image"`
}

type listPageOut struct {
	Page  int      `json:"page"`
	Total int      `json:"total"`
	Items []listed `json:"items"`
}

// readList reads every recipe Mealie has, page by page. A list that is cut
// short or does not add up is an error: what is gone is told by this list,
// so a partial one must never be used.
func (s *Service) readList(ctx context.Context, conn *outside.Conn, root string) ([]listed, error) {
	var all []listed
	seen := map[string]bool{}
	for page := 1; page <= maxPages; page++ {
		var got listPageOut
		path := "/recipes?orderBy=updatedAt&orderDirection=desc&page=" + strconv.Itoa(page) + "&perPage=" + strconv.Itoa(listPage)
		if err := conn.JSON(ctx, mealieCall(conn, root, path), &got); err != nil {
			return nil, fmt.Errorf("meals: list mealie recipes: %w", refused(err))
		}
		for _, it := range got.Items {
			if it.ID == "" || seen[it.ID] {
				continue
			}
			seen[it.ID] = true
			all = append(all, it)
		}
		if len(got.Items) == 0 || len(all) >= got.Total {
			if len(all) != got.Total {
				return nil, fmt.Errorf("meals: mealie listed %d of %d recipes: %w", len(all), got.Total, outside.ErrUnreachable)
			}
			return all, nil
		}
	}
	_ = kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "sync", Subject: MealieKey, Source: kit.SourceSync, Refused: true,
		Title:  "Mealie has more recipes than Meals reads",
		Detail: "Meals reads up to " + strconv.Itoa(maxPages*listPage) + " recipes. Nothing was changed.",
	})
	return nil, fmt.Errorf("meals: mealie list ran past %d pages: %w", maxPages, outside.ErrUnreachable)
}

// pull brings the recipes Mealie has into ours. It reads the whole list, then
// fetches only the recipes that changed since what is kept, saves them, and
// archives the ones Mealie no longer lists. Any failure to reach Mealie stops
// the run with what is kept left as it was, and nothing is archived: only a
// list read whole says what is gone. A recipe that cannot be stored is
// skipped and written in the log.
func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	root, err := mealieBase(conn)
	if err != nil {
		return home.SyncReport{}, err
	}
	group, err := readSelf(ctx, conn, root)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("meals: read mealie user: %w", err)
	}
	list, err := s.readList(ctx, conn, root)
	if err != nil {
		return home.SyncReport{}, err
	}
	have, err := knownSources(ctx, s.deps.DB)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("meals: read kept recipes: %w", err)
	}
	kept := make(map[string]known, len(have))
	for _, k := range have {
		kept[k.SourceID] = k
	}
	rereads, err := s.rereads(ctx)
	if err != nil {
		return home.SyncReport{}, err
	}
	report := home.SyncReport{Fetched: len(list)}
	listedIDs := make(map[string]bool, len(list))
	skipped, added, changed, archived := 0, 0, 0, 0
	for i := range list {
		it := &list[i]
		listedIDs[it.ID] = true
		if it.Slug == "" {
			continue
		}
		at := mealieTime(it.UpdatedAt)
		if k, ok := kept[it.ID]; ok && !k.Archived && at != nil && k.At != nil && k.At.Equal(*at) && k.Image == imageTokenOf(it.Image) && !rereads[it.ID] {
			continue
		}
		var full mealieRecipe
		err := conn.JSON(ctx, mealieCall(conn, root, "/recipes/"+url.PathEscape(it.Slug)), &full)
		switch {
		case outside.StatusOf(err) == http.StatusNotFound:
			continue // gone since the list was read; the next run sees it
		case err != nil:
			return home.SyncReport{}, fmt.Errorf("meals: read mealie recipe: %w", refused(err))
		}
		if full.ID != it.ID {
			return home.SyncReport{}, fmt.Errorf("meals: mealie answered another recipe: %w", outside.ErrUnreachable)
		}
		src := toSource(&full, mealieTime(full.UpdatedAt))
		if _, err := Upsert(ctx, s.deps.DB, &src); err != nil {
			if !errors.Is(err, ErrTooBig) {
				return home.SyncReport{}, err
			}
			skipped++
			s.skipped(ctx, it.Name, err)
			continue
		}
		report.Changed++
		if _, was := kept[it.ID]; was {
			changed++
			report.Changes = append(report.Changes, home.Altered("recipe", src.Title, ""))
		} else {
			added++
			report.Changes = append(report.Changes, home.Added("recipe", src.Title, ""))
		}
	}
	for _, k := range have {
		if k.Archived || listedIDs[k.SourceID] {
			continue
		}
		switch err := ArchiveSource(ctx, s.deps.DB, k.SourceID); {
		case err == nil:
			archived++
			report.Changed++
			report.Changes = append(report.Changes, home.Removed("recipe", k.Title, ""))
		case !errors.Is(err, store.ErrNotFound):
			return home.SyncReport{}, err
		}
	}
	s.recordRead(ctx, len(list), added, changed, archived, skipped)
	// Kept only once the run has read Mealie through: its row is what says a
	// sync has succeeded (see hint).
	if err := s.deps.DB.WorkerStateSet(ctx, groupState, s.deps.DB.Now(), groupData{GroupSlug: group}); err != nil {
		return home.SyncReport{}, fmt.Errorf("meals: keep group slug: %w", err)
	}
	report.Summary = strconv.Itoa(len(list)) + " recipes in Mealie."
	if skipped > 0 {
		report.Summary = strings.TrimSuffix(report.Summary, ".") + ", " + strconv.Itoa(skipped) + " skipped."
	}
	return report, nil
}

// recordRead writes what a run did in the log, also when it read nothing:
// how many recipes Mealie listed and how many were added, changed and
// archived. No address and no key.
func (s *Service) recordRead(ctx context.Context, listed, added, changed, archived, skipped int) {
	detail := fmt.Sprintf("Mealie listed %d. Added %d, changed %d, archived %d.", listed, added, changed, archived)
	if skipped > 0 {
		detail += fmt.Sprintf(" Skipped %d.", skipped)
	}
	_ = kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "sync", Subject: MealieKey, Source: kit.SourceSync,
		Title: "Read recipes from Mealie", Detail: detail,
	})
}

// hint tells a parent what a connected Mealie that gave no recipe means. It
// reads only what is kept: a sync has gone through (its groupState row is
// written only then, so a Check alone leaves none) and no recipe has ever
// come from Mealie.
func (s *Service) hint(ctx context.Context, _ map[string]string, state string) string {
	if state != kit.IntegrationConnected {
		return ""
	}
	if _, err := s.deps.DB.WorkerStateGet(ctx, groupState); err != nil {
		return ""
	}
	n, err := store.QueryOne(ctx, s.deps.DB, "count read recipes", store.Value[int],
		`SELECT count(*) FROM meal_recipes WHERE source_id IS NOT NULL`)
	if err != nil || n > 0 {
		return ""
	}
	return noRecipesHint
}

// noRecipesHint is what Admin says beside a Mealie that listed no recipe.
const noRecipesHint = "Connected. Mealie shows this key no recipes."

// skipped writes a recipe the tables would not hold in the log, by its title.
func (s *Service) skipped(ctx context.Context, title string, why error) {
	_ = kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "sync", Subject: MealieKey, Source: kit.SourceSync, Refused: true,
		Title: "Skipped recipe " + title, Detail: "Mealie's recipe is more than Meals keeps, so it was left out.", Err: why,
	})
}

// maxRereads is the most recipes one sync fetches again only because the
// parser now reads a line it left as written; the rest wait for the next run.
const maxRereads = 10

// rereads names the kept recipes to fetch again though Mealie says they did
// not change: those with a line that parseLine reads now but did not when the
// recipe was written (the parser improved, or the recipe was kept before it
// existed). A line it still cannot read does not count, so a recipe is
// fetched again once, not on every run.
func (s *Service) rereads(ctx context.Context) (map[string]bool, error) {
	lines, err := unreadLines(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("meals: read kept lines: %w", err)
	}
	out := map[string]bool{}
	for id, texts := range lines {
		if len(out) >= maxRereads {
			break
		}
		for _, text := range texts {
			if _, ok := parseLine(text); ok {
				out[id] = true
				break
			}
		}
	}
	return out, nil
}
