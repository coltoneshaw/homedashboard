package projects

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	eventTemplates = ID + ".templates"

	// mostTemplateRows is how many rows a saved template keeps; a project
	// with more gives its first ones.
	mostTemplateRows = 40
	// mostTemplateTiles is how many tiles a saved template keeps, as the
	// schema holds.
	mostTemplateTiles = 30
	// mostNotes and noteLength are a template's note lines, as the schema
	// holds.
	mostNotes  = 6
	noteLength = 80
	// mostLists is how many lists a template has, the tasks list among
	// them, as the schema holds.
	mostLists = 6

	builtInSentence = "A template that comes with the app cannot be changed."
)

// The settings keys a saved tile takes out when they hold the old
// project's own value, for the screen to set from the new project.
const (
	fromListID   = "listId"
	fromBoardKey = "boardKey"
	fromDay      = "day"
	fromPeople   = "people"
	fromTitle    = "title"
)

// templateRoutes are the routes of a parent's own templates.
func (s *Service) templateRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-project-template", http.MethodGet, "/projects/templates/{id}",
		"A template's lists and the tiles a saved one keeps", "Projects", auth.CapParent), s.template)
	huma.Register(api, kit.Op("save-project-template", http.MethodPost, "/projects/{id}/template",
		"Save a project as a template", "Projects", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Parents only. Keeps each list the project has in use, in order, with its rows (the first 40 "+
			"of each, ticked or not) but no prices; its template's note lines, day label and dinner; and its board's "+
			"tiles, each tile's settings without the project's own lists, board, day, people and name. A tile on a "+
			"list put away is left out. A project going or over may be saved; one the parent may not see answers 404."),
		kit.Tells(eventTemplates, ID)), s.saveTemplate)
	huma.Register(api, kit.Op("change-project-template", http.MethodPatch, "/projects/templates/{id}",
		"Change a saved template", "Projects", auth.CapParent,
		kit.Describe("Parents only. A template that comes with the app answers 409."),
		kit.Tells(eventTemplates, ID)), s.changeTemplate)
	huma.Register(api, kit.Op("put-project-template-lists", http.MethodPut, "/projects/templates/{id}/lists",
		"Replace a saved template's lists", "Projects", auth.CapParent,
		kit.Describe("Parents only. Every list, in order, the tasks list first (no name, no price), each with its "+
			"rows, at most 40. A list sent with its id keeps it and the tiles on it; a list the template had that "+
			"is not sent is removed, and so are the tiles on it. Only the tasks list has rows for a parent. A "+
			"template that comes with the app answers 409."),
		kit.Tells(eventTemplates, ID)), s.putTemplateLists)
	huma.Register(api, kit.Op("remove-project-template", http.MethodDelete, "/projects/templates/{id}",
		"Remove a saved template", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. A project made from it keeps going, with no templateId. A template that comes "+
			"with the app answers 409."),
		kit.Tells(eventTemplates, ID)), s.removeTemplate)
}

type templateIDInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The template's id."`
}

type templateDetailOutput struct {
	Body wire.ProjectTemplateDetail
}

type templateOutput struct {
	Body wire.ProjectTemplate
}

func (s *Service) template(ctx context.Context, in *templateIDInput) (*templateDetailOutput, error) {
	d, err := s.templateDetail(ctx, s.deps.DB, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &templateDetailOutput{Body: d}, nil
}

// storedTile is a tile as a saved template keeps it: the wire's tile, and
// the template list its listId is when that is not the tasks list. The
// screen is told the list's place (ListAt), worked out when it reads, so a
// tile follows its list when a parent puts the lists in another order.
type storedTile struct {
	wire.TemplateTile
	ListID int64 `json:"templateListId,omitempty"`
}

// templateDetail is a template, its lists and its tiles on the wire.
func (s *Service) templateDetail(ctx context.Context, q store.Querier, id int64) (wire.ProjectTemplateDetail, error) {
	t, err := getTemplate(ctx, q, id)
	if err != nil {
		return wire.ProjectTemplateDetail{}, fmt.Errorf("projects: template %d: %w", id, err)
	}
	lists, err := listTemplateLists(ctx, q, id)
	if err != nil {
		return wire.ProjectTemplateDetail{}, fmt.Errorf("projects: template %d: %w", id, err)
	}
	stored, err := storedTiles(ctx, q, id)
	if err != nil {
		return wire.ProjectTemplateDetail{}, err
	}
	out := wire.ProjectTemplateDetail{
		Template: templateFor(&t), Lists: make([]wire.ProjectTemplateList, len(lists)), Tiles: tilesAt(stored, lists),
	}
	for i := range lists {
		l := &lists[i]
		rows := make([]wire.ProjectTemplateRow, len(l.items))
		for j := range l.items {
			it := &l.items[j]
			rows[j] = wire.ProjectTemplateRow{ID: it.id, Name: it.title, Note: it.note, DaysBefore: it.daysBefore, Who: it.who}
		}
		out.Lists[i] = wire.ProjectTemplateList{ID: l.id, IsTasks: l.isTasks, UsesPrice: l.usesPrice, Rows: rows}
		if !l.isTasks {
			out.Lists[i].Name = &l.name
		}
	}
	return out, nil
}

// storedTiles is the tiles a template keeps.
func storedTiles(ctx context.Context, q store.Querier, id int64) ([]storedTile, error) {
	raw, err := getTemplateTiles(ctx, q, id)
	if err != nil {
		return nil, fmt.Errorf("projects: template %d: %w", id, err)
	}
	tiles := []storedTile{}
	if err := json.Unmarshal(raw, &tiles); err != nil {
		return nil, fmt.Errorf("projects: template %d tiles: %w", id, err)
	}
	return tiles, nil
}

// tilesAt is stored tiles on the wire, each that takes a list from the
// project told the place of its list among lists. A tile whose list is not
// there is left out: it never falls back to the tasks list.
func tilesAt(stored []storedTile, lists []templateList) []wire.TemplateTile {
	at := make(map[int64]int, len(lists))
	for i := range lists {
		if !lists[i].isTasks {
			at[lists[i].id] = i
		}
	}
	tiles := make([]wire.TemplateTile, 0, len(stored))
	for i := range stored {
		t := stored[i].TemplateTile
		t.ListAt = nil
		if slices.Contains(t.FromProject, fromListID) {
			place := 0
			if stored[i].ListID != 0 {
				p, ok := at[stored[i].ListID]
				if !ok {
					continue
				}
				place = p
			}
			t.ListAt = &place
		}
		tiles = append(tiles, t)
	}
	return tiles
}

// templateFor is a template on the wire.
func templateFor(t *templateRow) wire.ProjectTemplate {
	return wire.ProjectTemplate{
		ID: t.id, Name: t.name, Blurb: t.blurb, DayLabel: dayLabel(t.dayMeans),
		IsSaved: t.isSaved, Rows: t.rows, Lists: t.lists, HasDinner: t.hasDinner, Key: t.key, Notes: t.notes,
	}
}

type saveTemplateInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The project's id."`
	Body wire.ProjectTemplateSave
}

func (s *Service) saveTemplate(ctx context.Context, in *saveTemplateInput) (*templateOutput, error) {
	t, err := s.saveAsTemplate(ctx, in.ID, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &templateOutput{Body: templateFor(&t)}, nil
}

// saveAsTemplate keeps a project the parent may see as a template: its
// rows, its template's head and its board's tiles. A project the parent
// may not see answers as one not there.
func (s *Service) saveAsTemplate(ctx context.Context, id int64, in *wire.ProjectTemplateSave) (templateRow, error) {
	name := kit.PlainTextMax(in.Name, 60)
	if name == "" {
		return templateRow{}, kit.Invalid("A template needs a name.")
	}
	blurb := kit.PlainTextMax(in.Blurb, 120)
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return templateRow{}, fmt.Errorf("projects: save template %d: %w", id, err)
	}
	if !sight.Can(true, projectChain(id)...) {
		return templateRow{}, fmt.Errorf("projects: save template %d: %w", id, store.ErrNotFound)
	}
	madeBy, _ := kit.Actor(ctx)
	var out templateRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		p, err := getProject(ctx, tx, id)
		if err != nil {
			return err
		}
		head := savedTemplate{name: name, blurb: blurb, dayMeans: "on", hasDinner: p.dinner != nil, madeBy: madeBy}
		if p.templateID != nil {
			src, err := getTemplate(ctx, tx, *p.templateID)
			if err == nil {
				head.dayMeans, head.hasDinner, head.notes = src.dayMeans, src.hasDinner, src.notes
			} else if !errors.Is(err, store.ErrNotFound) {
				return err
			}
		}
		people, err := s.deps.DB.PeopleListTx(ctx, tx)
		if err != nil {
			return err
		}
		lists, err := s.listsToSave(ctx, tx, &p, people)
		if err != nil {
			return err
		}
		head.tiles = []byte("[]")
		tid, err := createSavedTemplate(ctx, tx, &head)
		if err != nil {
			return err
		}
		ids, err := addTemplateLists(ctx, tx, tid, 0, lists)
		if err != nil {
			return err
		}
		kept := make(map[int64]int64, len(ids))
		for i := range ids {
			if i > 0 {
				kept[p.lists[i].id] = ids[i]
			}
		}
		boardTiles, err := s.boards.HeldTilesTx(ctx, tx, p.boardKey)
		if err != nil {
			return err
		}
		tiles, err := json.Marshal(tilesFromBoard(&p, boardTiles, kept))
		if err != nil {
			return fmt.Errorf("tiles: %w", err)
		}
		if err := setTemplateTiles(ctx, tx, tid, tiles); err != nil {
			return err
		}
		out, err = getTemplate(ctx, tx, tid)
		return err
	})
	if err != nil {
		return templateRow{}, fmt.Errorf("projects: save template %d: %w", id, err)
	}
	return out, nil
}

// listsToSave is a template's lists from each list p has in use, in order:
// its name, its price setting and its rows. The tasks list keeps no name
// of its own and no price. Prices are never kept.
func (s *Service) listsToSave(ctx context.Context, tx store.Tx, p *projectRow, people []store.Person) ([]templateList, error) {
	lists := make([]templateList, len(p.lists))
	for i := range p.lists {
		l, rows, err := s.lists.HeldTx(ctx, tx, p.lists[i].id)
		if err != nil {
			return nil, err
		}
		tasks := i == 0
		lists[i] = templateList{isTasks: tasks, items: itemsFromList(p, rows, people, tasks)}
		if !tasks {
			lists[i].name = kit.PlainTextMax(l.Name, 60)
			lists[i].usesPrice = l.UsesPrice
			if lists[i].name == "" {
				lists[i].name = "List " + strconv.Itoa(i+1)
			}
		}
	}
	return lists, nil
}

// itemsFromList is a template's rows from a project's list rows, the first
// mostTemplateRows: each row's name and note, its days before the
// project's day (0 for a row with no day or one after it), and, on the
// tasks list, a parent's row for a parent. Ticked or not does not matter.
func itemsFromList(p *projectRow, rows []store.ListItem, people []store.Person, tasks bool) []templateItem {
	parents := map[int64]bool{}
	for i := range people {
		if people[i].Role == "parent" {
			parents[people[i].ID] = true
		}
	}
	items := make([]templateItem, 0, min(len(rows), mostTemplateRows))
	for i := range rows {
		if len(items) == mostTemplateRows {
			break
		}
		r := &rows[i]
		title := kit.PlainTextMax(r.Name, 120)
		if title == "" {
			continue
		}
		it := templateItem{title: title, note: kit.PlainTextMax(r.Note, 200), who: whoAnyone}
		if p.day != nil && r.Day != nil {
			it.daysBefore = min(max(p.day.Sub(*r.Day), 0), 365)
		}
		if tasks && parents[r.PersonID] {
			it.who = whoParent
		}
		items = append(items, it)
	}
	return items
}

// tilesFromBoard is a saved template's tiles from a project's board, the
// first mostTemplateTiles. A tile keeps its widget, size and row start; its
// schedule and show-when are not kept. Each top-level settings key that
// holds the project's own list, board, day, people or name is taken out and
// named in FromProject, so a project made from the template never points at
// this one's lists or board. A tile on one of the project's other lists in
// use keeps the template list it became (kept, by the project list's id); a
// tile on a list put away is left out. Nested settings are not walked.
func tilesFromBoard(p *projectRow, items []store.BoardItem, kept map[int64]int64) []storedTile {
	tiles := make([]storedTile, 0, min(len(items), mostTemplateTiles))
	for i := range items {
		if len(tiles) == mostTemplateTiles {
			break
		}
		it := &items[i]
		on, away := tileList(p, it.Settings)
		if away {
			continue
		}
		t := storedTile{TemplateTile: wire.TemplateTile{
			Widget: it.Widget, Size: strconv.Itoa(it.Cols) + "x" + strconv.Itoa(it.Rows), IsRowStart: it.StartsRow,
		}}
		t.Settings, t.FromProject = stripOwn(p, it.Settings)
		if slices.Contains(t.FromProject, fromListID) {
			t.ListID = kept[on]
		}
		tiles = append(tiles, t)
	}
	return tiles
}

// stripOwn is settings without the top-level keys that hold the project's
// own values, and the keys taken out. Settings that are not a JSON object
// are kept as they are: they have no keys.
func stripOwn(p *projectRow, settings []byte) (kept json.RawMessage, from []string) {
	if len(bytes.TrimSpace(settings)) == 0 {
		return nil, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(settings, &fields); err != nil || fields == nil {
		return json.RawMessage(settings), nil
	}
	for _, key := range []string{fromListID, fromBoardKey, fromDay, fromPeople, fromTitle} {
		v, ok := fields[key]
		if ok && isOwn(p, key, v) {
			delete(fields, key)
			from = append(from, key)
		}
	}
	if len(from) == 0 {
		return json.RawMessage(settings), nil
	}
	if len(fields) == 0 {
		return nil, from
	}
	out, err := json.Marshal(fields)
	if err != nil {
		return nil, from
	}
	return out, from
}

// isOwn says a settings value is the project's own for that key: for a
// list id, any list it has in use. A list id or a board key counts as a number or a string, so neither spelling keeps
// a pointer at the old project.
func isOwn(p *projectRow, key string, v json.RawMessage) bool {
	var s string
	isString := json.Unmarshal(v, &s) == nil
	switch key {
	case fromListID:
		id := listIDOf(v)
		for _, l := range p.lists {
			if id == strconv.FormatInt(l.id, 10) {
				return true
			}
		}
		return false
	case fromBoardKey:
		return isString && s == p.boardKey
	case fromDay:
		return isString && p.day != nil && s == p.day.String()
	case fromTitle:
		return isString && s == p.name
	case fromPeople:
		var ids []int64
		if json.Unmarshal(v, &ids) != nil {
			return false
		}
		slices.Sort(ids)
		own := slices.Clone(p.personIDs)
		slices.Sort(own)
		return slices.Equal(slices.Compact(ids), slices.Compact(own))
	}
	return false
}

type changeTemplateInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The template's id."`
	Body wire.ProjectTemplateChange
}

func (s *Service) changeTemplate(ctx context.Context, in *changeTemplateInput) (*templateOutput, error) {
	c, err := templateChangeOf(&in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var out templateRow
	err = s.inSavedTemplate(ctx, in.ID, func(tx store.Tx) error {
		if err := updateTemplate(ctx, tx, in.ID, c); err != nil {
			return err
		}
		out, err = getTemplate(ctx, tx, in.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &templateOutput{Body: templateFor(&out)}, nil
}

// templateChangeOf reads a change, with each text made plain.
func templateChangeOf(in *wire.ProjectTemplateChange) (*templateChange, error) {
	c := &templateChange{hasDinner: in.HasDinner}
	if in.Name != nil {
		name := kit.PlainTextMax(*in.Name, 60)
		if name == "" {
			return nil, kit.Invalid("A template needs a name.")
		}
		c.name = &name
	}
	if in.Blurb != nil {
		blurb := kit.PlainTextMax(*in.Blurb, 120)
		c.blurb = &blurb
	}
	if in.DayLabel != nil {
		means := "on"
		if *in.DayLabel == "Done by" {
			means = "by"
		}
		c.dayMeans = &means
	}
	if in.Notes != nil {
		if len(*in.Notes) > mostNotes {
			return nil, kit.Invalid("A template has at most 6 note lines.")
		}
		c.setNotes = true
		for _, n := range *in.Notes {
			line := kit.PlainText(n)
			if line == "" || len([]rune(line)) > noteLength {
				return nil, kit.Invalid("Each note line is 1 to 80 characters.")
			}
			c.notes = append(c.notes, line)
		}
	}
	return c, nil
}

type putTemplateListsInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The template's id."`
	Body wire.ProjectTemplateLists
}

func (s *Service) putTemplateLists(ctx context.Context, in *putTemplateListsInput) (*templateDetailOutput, error) {
	lists, err := templateListsOf(&in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var out wire.ProjectTemplateDetail
	err = s.inSavedTemplate(ctx, in.ID, func(tx store.Tx) error {
		had, err := listTemplateLists(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		if err := keepIDs(lists, had); err != nil {
			return err
		}
		ids, err := replaceTemplateLists(ctx, tx, in.ID, lists)
		if err != nil {
			return err
		}
		if err := dropLostTiles(ctx, tx, in.ID, ids); err != nil {
			return err
		}
		out, err = s.templateDetail(ctx, tx, in.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &templateDetailOutput{Body: out}, nil
}

// templateListsOf reads the lists of a PUT, each text made plain: the
// first is the tasks list, with no name and no price; every other has a
// name no other has, and rows handed to anyone. The ids are read, not
// checked: keepIDs does that against the template.
func templateListsOf(in *wire.ProjectTemplateLists) ([]templateList, error) {
	if len(in.Lists) == 0 || len(in.Lists) > mostLists {
		return nil, kit.Invalid("A template has 1 to 6 lists.")
	}
	lists := make([]templateList, len(in.Lists))
	names := map[string]bool{}
	for i := range in.Lists {
		l := &in.Lists[i]
		tasks := i == 0
		out := templateList{isTasks: tasks, usesPrice: l.UsesPrice}
		if l.ID != nil {
			out.id = *l.ID
		}
		switch {
		case tasks && l.Name != nil:
			return nil, kit.Invalid("The first list is the tasks list: it has no name.")
		case tasks && l.UsesPrice:
			return nil, kit.Invalid("The tasks list has no price.")
		case !tasks:
			if l.Name != nil {
				out.name = kit.PlainTextMax(*l.Name, 60)
			}
			if out.name == "" {
				return nil, kit.Invalid("Every list after the first needs a name.")
			}
			key := strings.ToLower(out.name)
			if names[key] {
				return nil, kit.Invalid("Two lists have the same name.")
			}
			names[key] = true
		}
		if len(l.Rows) > mostTemplateRows {
			return nil, kit.Invalid("A list has at most 40 rows.")
		}
		out.items = make([]templateItem, len(l.Rows))
		for j := range l.Rows {
			r := &l.Rows[j]
			title := kit.PlainTextMax(r.Name, 120)
			if title == "" {
				return nil, kit.Invalid("Every row needs a name.")
			}
			if !tasks && r.Who == whoParent {
				return nil, kit.Invalid("Only the tasks list has rows for a parent.")
			}
			out.items[j] = templateItem{title: title, note: kit.PlainTextMax(r.Note, 200), daysBefore: r.DaysBefore, who: r.Who}
		}
		lists[i] = out
	}
	return lists, nil
}

// keepIDs checks each id sent against the lists the template had: the
// tasks list keeps the tasks list's id whether sent or not, and every other
// id must be one of the template's other lists, sent once.
func keepIDs(lists, had []templateList) error {
	others := map[int64]bool{}
	var tasks int64
	for i := range had {
		if had[i].isTasks {
			tasks = had[i].id
		} else {
			others[had[i].id] = true
		}
	}
	if lists[0].id != 0 && lists[0].id != tasks {
		return kit.Invalid("The first list is the tasks list.")
	}
	lists[0].id = tasks
	seen := map[int64]bool{}
	for i := 1; i < len(lists); i++ {
		id := lists[i].id
		if id == 0 {
			continue
		}
		if !others[id] || seen[id] {
			return kit.Invalid("That list is not on this template.")
		}
		seen[id] = true
	}
	return nil
}

// dropLostTiles takes out of a template the tiles on a list it no longer
// has, in the same write that removed the list.
func dropLostTiles(ctx context.Context, tx store.Tx, id int64, lists []int64) error {
	tiles, err := storedTiles(ctx, tx, id)
	if err != nil {
		return err
	}
	kept := tiles[:0]
	for i := range tiles {
		if tiles[i].ListID == 0 || slices.Contains(lists, tiles[i].ListID) {
			kept = append(kept, tiles[i])
		}
	}
	if len(kept) == len(tiles) {
		return nil
	}
	raw, err := json.Marshal(kept)
	if err != nil {
		return fmt.Errorf("projects: template %d tiles: %w", id, err)
	}
	return setTemplateTiles(ctx, tx, id, raw)
}

func (s *Service) removeTemplate(ctx context.Context, in *templateIDInput) (*struct{}, error) {
	err := s.inSavedTemplate(ctx, in.ID, func(tx store.Tx) error {
		return deleteTemplate(ctx, tx, in.ID)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// inSavedTemplate runs write in a transaction holding a template a parent
// saved: one that comes with the app is refused, one not there is
// store.ErrNotFound.
func (s *Service) inSavedTemplate(ctx context.Context, id int64, write func(tx store.Tx) error) error {
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		t, err := getTemplateForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if !t.isSaved {
			return kit.Refuse(builtInSentence)
		}
		return write(tx)
	})
	if err != nil {
		return fmt.Errorf("projects: template %d: %w", id, err)
	}
	return nil
}

// listIDOf is a list id setting as digits, whether it was a number or a
// string, or "".
func listIDOf(v json.RawMessage) string {
	var n json.Number
	d := json.NewDecoder(bytes.NewReader(v))
	d.UseNumber()
	if d.Decode(&n) == nil {
		return n.String()
	}
	var s string
	if json.Unmarshal(v, &s) == nil {
		return s
	}
	return ""
}

// tileList is the list of p's that a tile's top-level listId is, and
// whether that list is put away; 0 when it is none of p's.
func tileList(p *projectRow, settings []byte) (id int64, away bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(settings, &fields) != nil {
		return 0, false
	}
	v, ok := fields[fromListID]
	if !ok {
		return 0, false
	}
	digits := listIDOf(v)
	for _, l := range p.lists {
		if digits == strconv.FormatInt(l.id, 10) {
			return l.id, false
		}
	}
	for _, l := range p.putAway {
		if digits == strconv.FormatInt(l.id, 10) {
			return l.id, true
		}
	}
	return 0, false
}
