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
		"A template's rows and the tiles a saved one keeps", "Projects", auth.CapParent), s.template)
	huma.Register(api, kit.Op("save-project-template", http.MethodPost, "/projects/{id}/template",
		"Save a project as a template", "Projects", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Parents only. Keeps the project's list rows (the first 40, ticked or not), its template's note "+
			"lines, day label and dinner, and its board's tiles, each tile's settings without the project's own "+
			"list, board, day, people and name. A project going or over may be saved; one the parent may not see "+
			"answers 404."),
		kit.Tells(eventTemplates, ID)), s.saveTemplate)
	huma.Register(api, kit.Op("change-project-template", http.MethodPatch, "/projects/templates/{id}",
		"Change a saved template", "Projects", auth.CapParent,
		kit.Describe("Parents only. A template that comes with the app answers 409."),
		kit.Tells(eventTemplates, ID)), s.changeTemplate)
	huma.Register(api, kit.Op("put-project-template-rows", http.MethodPut, "/projects/templates/{id}/rows",
		"Replace a saved template's rows", "Projects", auth.CapParent,
		kit.Describe("Parents only. The whole list of rows, in order, at most 40. A template that comes with the app "+
			"answers 409."),
		kit.Tells(eventTemplates, ID)), s.putTemplateRows)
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

// templateDetail is a template, its rows and its tiles on the wire.
func (s *Service) templateDetail(ctx context.Context, q store.Querier, id int64) (wire.ProjectTemplateDetail, error) {
	t, err := getTemplate(ctx, q, id)
	if err != nil {
		return wire.ProjectTemplateDetail{}, fmt.Errorf("projects: template %d: %w", id, err)
	}
	items, err := listTemplateItems(ctx, q, id)
	if err != nil {
		return wire.ProjectTemplateDetail{}, fmt.Errorf("projects: template %d: %w", id, err)
	}
	raw, err := getTemplateTiles(ctx, q, id)
	if err != nil {
		return wire.ProjectTemplateDetail{}, fmt.Errorf("projects: template %d: %w", id, err)
	}
	tiles := []wire.TemplateTile{}
	if err := json.Unmarshal(raw, &tiles); err != nil {
		return wire.ProjectTemplateDetail{}, fmt.Errorf("projects: template %d tiles: %w", id, err)
	}
	rows := make([]wire.ProjectTemplateRow, len(items))
	for i := range items {
		it := &items[i]
		rows[i] = wire.ProjectTemplateRow{ID: it.id, Name: it.title, Note: it.note, DaysBefore: it.daysBefore, Who: it.who}
	}
	return wire.ProjectTemplateDetail{Template: templateFor(&t), Rows: rows, Tiles: tiles}, nil
}

// templateFor is a template on the wire.
func templateFor(t *templateRow) wire.ProjectTemplate {
	return wire.ProjectTemplate{
		ID: t.id, Name: t.name, Blurb: t.blurb, DayLabel: dayLabel(t.dayMeans),
		IsSaved: t.isSaved, Rows: t.rows, HasDinner: t.hasDinner, Key: t.key, Notes: t.notes,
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
		listRows, err := s.lists.HeldRowsTx(ctx, tx, p.listID)
		if err != nil {
			return err
		}
		people, err := s.deps.DB.PeopleListTx(ctx, tx)
		if err != nil {
			return err
		}
		items := itemsFromList(&p, listRows, people)
		boardTiles, err := s.boards.HeldTilesTx(ctx, tx, p.boardKey)
		if err != nil {
			return err
		}
		if head.tiles, err = json.Marshal(tilesFromBoard(&p, boardTiles)); err != nil {
			return fmt.Errorf("tiles: %w", err)
		}
		tid, err := createSavedTemplate(ctx, tx, &head, items)
		if err != nil {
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

// itemsFromList is a template's rows from a project's list rows, the first
// mostTemplateRows: each row's name and note, its days before the
// project's day (0 for a row with no day or one after it), and a parent's
// row for a parent. Ticked or not does not matter.
func itemsFromList(p *projectRow, rows []store.ListItem, people []store.Person) []templateItem {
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
		if parents[r.PersonID] {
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
// this one's list or board. A tile whose listId is another of the
// project's lists is left out: only the tasks list is kept for now. Nested
// settings are not walked.
func tilesFromBoard(p *projectRow, items []store.BoardItem) []wire.TemplateTile {
	tiles := make([]wire.TemplateTile, 0, min(len(items), mostTemplateTiles))
	for i := range items {
		if len(tiles) == mostTemplateTiles {
			break
		}
		it := &items[i]
		if onOtherList(p, it.Settings) {
			continue
		}
		t := wire.TemplateTile{
			Widget: it.Widget, Size: strconv.Itoa(it.Cols) + "x" + strconv.Itoa(it.Rows), IsRowStart: it.StartsRow,
		}
		t.Settings, t.FromProject = stripOwn(p, it.Settings)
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

// isOwn says a settings value is the project's own for that key. A list id
// or a board key counts as a number or a string, so neither spelling keeps
// a pointer at the old project.
func isOwn(p *projectRow, key string, v json.RawMessage) bool {
	var s string
	isString := json.Unmarshal(v, &s) == nil
	switch key {
	case fromListID:
		return listIDOf(v) == strconv.FormatInt(p.listID, 10)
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

type putTemplateRowsInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The template's id."`
	Body wire.ProjectTemplateRows
}

func (s *Service) putTemplateRows(ctx context.Context, in *putTemplateRowsInput) (*templateDetailOutput, error) {
	if len(in.Body.Rows) > mostTemplateRows {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("A template has at most 40 rows."))
	}
	items := make([]templateItem, len(in.Body.Rows))
	for i := range in.Body.Rows {
		r := &in.Body.Rows[i]
		title := kit.PlainTextMax(r.Name, 120)
		if title == "" {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Every row needs a name."))
		}
		items[i] = templateItem{title: title, note: kit.PlainTextMax(r.Note, 200), daysBefore: r.DaysBefore, who: r.Who}
	}
	var out wire.ProjectTemplateDetail
	err := s.inSavedTemplate(ctx, in.ID, func(tx store.Tx) error {
		if err := replaceTemplateItems(ctx, tx, in.ID, items); err != nil {
			return err
		}
		var err error
		out, err = s.templateDetail(ctx, tx, in.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &templateDetailOutput{Body: out}, nil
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

// onOtherList says a tile's top-level listId is one of the project's lists
// other than its tasks list.
func onOtherList(p *projectRow, settings []byte) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(settings, &fields) != nil {
		return false
	}
	v, ok := fields[fromListID]
	if !ok {
		return false
	}
	id := listIDOf(v)
	for _, l := range append(append([]projectList{}, p.lists...), p.putAway...) {
		if !l.isTasks && id == strconv.FormatInt(l.id, 10) {
			return true
		}
	}
	return false
}
