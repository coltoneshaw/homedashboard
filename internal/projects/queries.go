package projects

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// templateRow is a template as the table keeps it, with how many rows it has.
type templateRow struct {
	id        int64
	key       *string
	name      string
	blurb     string
	dayMeans  string
	hasDinner bool
	isSaved   bool
	rows      int
	// notes are the short lines the screen puts on a note tile.
	notes []string
}

const templateColumns = `t.id, t.key, t.name, t.blurb, t.day_means, t.has_dinner, t.is_saved, t.notes,
	(SELECT count(*) FROM project_template_rows r WHERE r.template_id = t.id)`

func scanTemplate(row store.Row) (templateRow, error) {
	var t templateRow
	err := row.Scan(&t.id, &t.key, &t.name, &t.blurb, &t.dayMeans, &t.hasDinner, &t.isSaved, &t.notes, &t.rows)
	return t, err
}

// listTemplates is every template that is not put away, the ones that come
// with the app first.
func listTemplates(ctx context.Context, q store.Querier) ([]templateRow, error) {
	return store.QueryAll(ctx, q, "list project templates", scanTemplate,
		`SELECT `+templateColumns+` FROM project_templates t WHERE t.archived_at IS NULL ORDER BY t.is_saved, t.id`)
}

// getTemplate is a template that is not put away, or store.ErrNotFound.
func getTemplate(ctx context.Context, q store.Querier, id int64) (templateRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get project template %d", id), scanTemplate,
		`SELECT `+templateColumns+` FROM project_templates t WHERE t.id = $1 AND t.archived_at IS NULL`, id)
}

// templateItem is one row a template's list begins with.
type templateItem struct {
	title      string
	note       string
	daysBefore int
	// who is whom it is handed to: whoAnyone or whoParent.
	who string
}

// Whom a template row is handed to when a project is made.
const (
	whoAnyone = "anyone"
	whoParent = "parent"
)

const templateItemColumns = `title, note, days_before, who`

// listTemplateItems is a template's rows, in their order.
func listTemplateItems(ctx context.Context, q store.Querier, templateID int64) ([]templateItem, error) {
	return store.QueryAll(ctx, q, "list project template rows", func(row store.Row) (templateItem, error) {
		var it templateItem
		err := row.Scan(&it.title, &it.note, &it.daysBefore, &it.who)
		return it, err
	}, `SELECT `+templateItemColumns+` FROM project_template_rows WHERE template_id = $1 ORDER BY sort_order, id`, templateID)
}

// createBuiltInTemplate keeps a template that comes with the app and its
// rows, once: a key already there is left as it is, and says false.
func createBuiltInTemplate(ctx context.Context, tx store.Tx, t *templateRow, items []templateItem) (bool, error) {
	ids, err := store.QueryAll(ctx, tx, "create project template", scanID, `
		INSERT INTO project_templates (key, name, blurb, day_means, has_dinner, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (key) WHERE key IS NOT NULL DO NOTHING
		RETURNING id`, t.key, t.name, t.blurb, t.dayMeans, t.hasDinner, notesOrEmpty(t.notes))
	if err != nil || len(ids) == 0 {
		return false, err
	}
	for i, it := range items {
		who := it.who
		if who == "" {
			who = whoAnyone
		}
		if err := store.ExecOne(ctx, tx, "create project template row", `
			INSERT INTO project_template_rows (template_id, title, note, days_before, sort_order, who)
			VALUES ($1, $2, $3, $4, $5, $6)`, ids[0], it.title, it.note, it.daysBefore, i, who); err != nil {
			return false, err
		}
	}
	return true, nil
}

// notesOrEmpty is a template's note lines, never nil, for a NOT NULL array.
func notesOrEmpty(notes []string) []string {
	if notes == nil {
		return []string{}
	}
	return notes
}

func scanID(row store.Row) (int64, error) {
	var id int64
	err := row.Scan(&id)
	return id, err
}

// projectRow is a project as the table keeps it, with its people, its
// template's key and what its day means.
type projectRow struct {
	id            int64
	name          string
	day           dates.Date
	templateID    *int64
	templateKey   *string
	dayMeans      string
	boardKey      string
	listID        int64
	state         string
	isForEveryone bool
	startTime     *dates.TimeOfDay
	endTime       *dates.TimeOfDay
	dinner        *string
	personIDs     []int64
}

const projectColumns = `p.id, p.name, p.day, p.template_id, t.key, coalesce(t.day_means, 'on'), p.board_key, p.list_id,
	p.state, p.is_for_everyone, p.start_time, p.end_time, p.dinner,
	coalesce((SELECT array_agg(pp.person_id ORDER BY pp.person_id) FROM project_people pp WHERE pp.project_id = p.id), '{}')`

const projectFrom = ` FROM projects p LEFT JOIN project_templates t ON t.id = p.template_id`

func scanProject(row store.Row) (projectRow, error) {
	var p projectRow
	err := row.Scan(&p.id, &p.name, &p.day, &p.templateID, &p.templateKey, &p.dayMeans, &p.boardKey, &p.listID,
		&p.state, &p.isForEveryone, &p.startTime, &p.endTime, &p.dinner, &p.personIDs)
	return p, err
}

// listProjects is every project, going first, each by its day.
func listProjects(ctx context.Context, q store.Querier) ([]projectRow, error) {
	return store.QueryAll(ctx, q, "list projects", scanProject,
		`SELECT `+projectColumns+projectFrom+` ORDER BY p.state = 'over', p.day, p.id`)
}

// listGoingBetween is every going project with its day from one date to
// another, by its day.
func listGoingBetween(ctx context.Context, q store.Querier, from, to dates.Date) ([]projectRow, error) {
	return store.QueryAll(ctx, q, "list going projects", scanProject,
		`SELECT `+projectColumns+projectFrom+` WHERE p.state = 'going' AND p.day BETWEEN $1 AND $2 ORDER BY p.day, p.id`, from, to)
}

// getProject is one project, or store.ErrNotFound.
func getProject(ctx context.Context, q store.Querier, id int64) (projectRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get project %d", id), scanProject,
		`SELECT `+projectColumns+projectFrom+` WHERE p.id = $1`, id)
}

// getProjectForUpdate is one project, held until the transaction ends, or
// store.ErrNotFound: two state changes at once take turns.
func getProjectForUpdate(ctx context.Context, tx store.Tx, id int64) (projectRow, error) {
	return store.QueryOne(ctx, tx, fmt.Sprintf("hold project %d", id), scanProject,
		`SELECT `+projectColumns+projectFrom+` WHERE p.id = $1 FOR UPDATE OF p`, id)
}

// newProject is what createProject keeps.
type newProject struct {
	id            int64
	name          string
	day           dates.Date
	templateID    int64
	boardKey      string
	listID        int64
	isForEveryone bool
	startTime     *dates.TimeOfDay
	endTime       *dates.TimeOfDay
	// dinner is what came of asking for one, nil when nobody asked.
	dinner    *string
	madeBy    int64
	personIDs []int64
}

// nextProjectID takes the next id from the projects identity, so a project's
// board and list can name it before its row is kept. The id is still the
// identity's own; nobody picks one.
func nextProjectID(ctx context.Context, tx store.Tx) (int64, error) {
	return store.QueryOne(ctx, tx, "next project id", scanID,
		`SELECT nextval(pg_get_serial_sequence('projects', 'id'))`)
}

// createProject keeps a project, under the id nextProjectID gave, and its
// people. store.ErrReferenced when a person is not there.
func createProject(ctx context.Context, tx store.Tx, p *newProject) error {
	err := store.ExecOne(ctx, tx, "create project", `
		INSERT INTO projects (id, name, day, template_id, board_key, list_id, is_for_everyone, made_by_id, created_at,
		                      start_time, end_time, dinner)
		OVERRIDING SYSTEM VALUE
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, 0), $9, $10, $11, $12)`,
		p.id, p.name, p.day, p.templateID, p.boardKey, p.listID, p.isForEveryone, p.madeBy, tx.Now(),
		p.startTime, p.endTime, p.dinner)
	if err != nil || len(p.personIDs) == 0 {
		return err
	}
	return store.Exec(ctx, tx, "add project people", `
		INSERT INTO project_people (project_id, person_id) SELECT $1, unnest($2::bigint[]) ON CONFLICT DO NOTHING`,
		p.id, p.personIDs)
}

// setProjectState says a project is over (at) or going (at nil).
func setProjectState(ctx context.Context, tx store.Tx, id int64, at *time.Time) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("set project %d state", id), `
		UPDATE projects SET state = CASE WHEN $2::timestamptz IS NULL THEN 'going' ELSE 'over' END,
		                    over_at = $2
		WHERE id = $1`, id, at)
}
