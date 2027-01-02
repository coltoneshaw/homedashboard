package projects

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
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
	lists     int
	// notes are the short lines the screen puts on a note tile.
	notes []string
}

const templateColumns = `t.id, t.key, t.name, t.blurb, t.day_means, t.has_dinner, t.is_saved, t.notes,
	(SELECT count(*) FROM project_template_rows r WHERE r.template_id = t.id),
	(SELECT count(*) FROM project_template_lists l WHERE l.template_id = t.id)`

func scanTemplate(row store.Row) (templateRow, error) {
	var t templateRow
	err := row.Scan(&t.id, &t.key, &t.name, &t.blurb, &t.dayMeans, &t.hasDinner, &t.isSaved, &t.notes, &t.rows, &t.lists)
	return t, err
}

// listTemplates is every template that is not put away, the ones that come
// with the app first; withSaved false leaves out the ones parents saved.
func listTemplates(ctx context.Context, q store.Querier, withSaved bool) ([]templateRow, error) {
	return store.QueryAll(ctx, q, "list project templates", scanTemplate,
		`SELECT `+templateColumns+` FROM project_templates t
		WHERE t.archived_at IS NULL AND ($1 OR NOT t.is_saved) ORDER BY t.is_saved, t.id`, withSaved)
}

// getTemplateForUpdate is a template that is not put away, held until the
// transaction ends, or store.ErrNotFound.
func getTemplateForUpdate(ctx context.Context, tx store.Tx, id int64) (templateRow, error) {
	return store.QueryOne(ctx, tx, fmt.Sprintf("hold project template %d", id), scanTemplate,
		`SELECT `+templateColumns+` FROM project_templates t WHERE t.id = $1 AND t.archived_at IS NULL FOR UPDATE OF t`, id)
}

// getTemplateTiles is the tiles a template keeps, as JSON.
func getTemplateTiles(ctx context.Context, q store.Querier, id int64) ([]byte, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get project template %d tiles", id), func(row store.Row) ([]byte, error) {
		var b []byte
		err := row.Scan(&b)
		return b, err
	}, `SELECT tiles FROM project_templates WHERE id = $1`, id)
}

// savedTemplate is what createSavedTemplate keeps.
type savedTemplate struct {
	name      string
	blurb     string
	dayMeans  string
	hasDinner bool
	notes     []string
	tiles     []byte
	madeBy    int64
}

// createSavedTemplate keeps a template a parent saved, with no lists yet:
// addTemplateLists gives them.
func createSavedTemplate(ctx context.Context, tx store.Tx, t *savedTemplate) (int64, error) {
	return store.QueryOne(ctx, tx, "create saved project template", scanID, `
		INSERT INTO project_templates (name, blurb, day_means, has_dinner, notes, tiles, is_saved, made_by_id)
		VALUES ($1, $2, $3, $4, $5, $6, true, NULLIF($7, 0))
		RETURNING id`, t.name, t.blurb, t.dayMeans, t.hasDinner, notesOrEmpty(t.notes), t.tiles, t.madeBy)
}

// setTemplateTiles puts tiles, as JSON, in place of a saved template's.
func setTemplateTiles(ctx context.Context, tx store.Tx, id int64, tiles []byte) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("set project template %d tiles", id),
		`UPDATE project_templates SET tiles = $2 WHERE id = $1 AND is_saved`, id, tiles)
}

// templateChange is a saved template's new head; nil keeps a field.
type templateChange struct {
	name      *string
	blurb     *string
	dayMeans  *string
	hasDinner *bool
	notes     []string
	setNotes  bool
}

// updateTemplate changes a saved template's head.
func updateTemplate(ctx context.Context, tx store.Tx, id int64, c *templateChange) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("update project template %d", id), `
		UPDATE project_templates SET
			name = coalesce($2, name), blurb = coalesce($3, blurb), day_means = coalesce($4, day_means),
			has_dinner = coalesce($5, has_dinner), notes = CASE WHEN $6 THEN $7 ELSE notes END
		WHERE id = $1 AND is_saved`, id, c.name, c.blurb, c.dayMeans, c.hasDinner, c.setNotes, notesOrEmpty(c.notes))
}

// templateList is one list a template begins with and its rows. The
// tasks list is first and has no name.
type templateList struct {
	// id is 0 for a list not kept yet.
	id        int64
	isTasks   bool
	name      string
	usesPrice bool
	items     []templateItem
}

// addTemplateLists keeps lists as a template's, in order from position
// from, each with its rows, and says the id each was given.
func addTemplateLists(ctx context.Context, tx store.Tx, templateID int64, from int, lists []templateList) ([]int64, error) {
	ids := make([]int64, len(lists))
	for i := range lists {
		l := &lists[i]
		id, err := store.QueryOne(ctx, tx, "create project template list", scanID, `
			INSERT INTO project_template_lists (template_id, sort_order, is_tasks, name, uses_price)
			VALUES ($1, $2, $3, NULLIF($4, ''), $5)
			RETURNING id`, templateID, from+i, l.isTasks, l.name, l.usesPrice)
		if err != nil {
			return nil, err
		}
		if err := addTemplateItems(ctx, tx, templateID, id, l.items); err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

// replaceTemplateLists puts lists in place of a template's, in order: a
// list with an id keeps it (the caller has checked it is the template's),
// one without is made, and a list the template had that is not among them
// is removed with its rows. Every row is put in again. It says each list's
// id.
func replaceTemplateLists(ctx context.Context, tx store.Tx, templateID int64, lists []templateList) ([]int64, error) {
	kept := make([]int64, 0, len(lists))
	for i := range lists {
		if lists[i].id != 0 {
			kept = append(kept, lists[i].id)
		}
	}
	if err := store.Exec(ctx, tx, fmt.Sprintf("clear project template %d rows", templateID),
		`DELETE FROM project_template_rows WHERE template_id = $1`, templateID); err != nil {
		return nil, err
	}
	if err := store.Exec(ctx, tx, fmt.Sprintf("remove project template %d lists", templateID),
		`DELETE FROM project_template_lists WHERE template_id = $1 AND NOT (id = ANY($2))`, templateID, kept); err != nil {
		return nil, err
	}
	ids := make([]int64, len(lists))
	for i := range lists {
		l := &lists[i]
		if l.id == 0 {
			made, err := addTemplateLists(ctx, tx, templateID, i, lists[i:i+1])
			if err != nil {
				return nil, err
			}
			ids[i] = made[0]
			continue
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("update project template list %d", l.id), `
			UPDATE project_template_lists SET sort_order = $3, name = NULLIF($4, ''), uses_price = $5
			WHERE template_id = $1 AND id = $2`, templateID, l.id, i, l.name, l.usesPrice); err != nil {
			return nil, err
		}
		if err := addTemplateItems(ctx, tx, templateID, l.id, l.items); err != nil {
			return nil, err
		}
		ids[i] = l.id
	}
	return ids, nil
}

// listTemplateLists is a template's lists in order, the tasks list first,
// each with its rows in their order.
func listTemplateLists(ctx context.Context, q store.Querier, templateID int64) ([]templateList, error) {
	lists, err := store.QueryAll(ctx, q, "list project template lists", func(row store.Row) (templateList, error) {
		var l templateList
		var name *string
		err := row.Scan(&l.id, &l.isTasks, &name, &l.usesPrice)
		if name != nil {
			l.name = *name
		}
		return l, err
	}, `SELECT id, is_tasks, name, uses_price FROM project_template_lists
		WHERE template_id = $1 ORDER BY sort_order`, templateID)
	if err != nil {
		return nil, err
	}
	items, err := listTemplateItems(ctx, q, templateID)
	if err != nil {
		return nil, err
	}
	at := make(map[int64]int, len(lists))
	for i := range lists {
		at[lists[i].id] = i
	}
	for _, it := range items {
		if i, ok := at[it.listID]; ok {
			lists[i].items = append(lists[i].items, it)
		}
	}
	return lists, nil
}

func addTemplateItems(ctx context.Context, tx store.Tx, templateID, listID int64, items []templateItem) error {
	for i, it := range items {
		who := it.who
		if who == "" {
			who = whoAnyone
		}
		if err := store.ExecOne(ctx, tx, "create project template row", `
			INSERT INTO project_template_rows (template_id, list_id, title, note, days_before, sort_order, who)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, templateID, listID, it.title, it.note, it.daysBefore, i, who); err != nil {
			return err
		}
	}
	return nil
}

// deleteTemplate removes a saved template and its rows; a project made
// from it keeps going with no template (ON DELETE SET NULL).
func deleteTemplate(ctx context.Context, tx store.Tx, id int64) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("delete project template %d", id),
		`DELETE FROM project_templates WHERE id = $1 AND is_saved`, id)
}

// getTemplate is a template that is not put away, or store.ErrNotFound.
func getTemplate(ctx context.Context, q store.Querier, id int64) (templateRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get project template %d", id), scanTemplate,
		`SELECT `+templateColumns+` FROM project_templates t WHERE t.id = $1 AND t.archived_at IS NULL`, id)
}

// templateItem is one row a template's list begins with.
type templateItem struct {
	id         int64
	listID     int64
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

const templateItemColumns = `id, list_id, title, note, days_before, who`

// listTemplateItems is a template's rows, each list's in their order.
func listTemplateItems(ctx context.Context, q store.Querier, templateID int64) ([]templateItem, error) {
	return store.QueryAll(ctx, q, "list project template rows", func(row store.Row) (templateItem, error) {
		var it templateItem
		err := row.Scan(&it.id, &it.listID, &it.title, &it.note, &it.daysBefore, &it.who)
		return it, err
	}, `SELECT `+templateItemColumns+` FROM project_template_rows WHERE template_id = $1 ORDER BY list_id, sort_order, id`, templateID)
}

// createBuiltInTemplate keeps a template that comes with the app and its
// lists, once: a key already there is left as it is, and says false.
func createBuiltInTemplate(ctx context.Context, tx store.Tx, t *templateRow, lists []templateList) (bool, error) {
	ids, err := store.QueryAll(ctx, tx, "create project template", scanID, `
		INSERT INTO project_templates (key, name, blurb, day_means, has_dinner, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (key) WHERE key IS NOT NULL DO NOTHING
		RETURNING id`, t.key, t.name, t.blurb, t.dayMeans, t.hasDinner, notesOrEmpty(t.notes))
	if err != nil || len(ids) == 0 {
		return false, err
	}
	if _, err := addTemplateLists(ctx, tx, ids[0], 0, lists); err != nil {
		return false, err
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
	id          int64
	name        string
	day         *dates.Date
	templateID  *int64
	templateKey *string
	dayMeans    string
	boardKey    string
	// listID is its tasks list, the first of lists.
	listID int64
	// lists are its lists in use, the tasks list first, then in the order
	// added or brought back.
	lists []projectList
	// putAway are the lists a parent put away, the oldest first.
	putAway       []projectList
	state         string
	isForEveryone bool
	startTime     *dates.TimeOfDay
	endTime       *dates.TimeOfDay
	dinner        *string
	// dinnerDay is the night its dinner was planned for, kept when the
	// day moves; nil unless dinner is planned or kept.
	dinnerDay *dates.Date
	personIDs []int64
	// linkedGoals are the goal series it links to, the first linked first,
	// whoever may see them; goals is those the reader may see, set by named.
	linkedGoals []int64
	goals       []int64
	// linkedMoney is the budget category it links to, nil for none; money
	// is what a parent is sent of it, set by named, and nil for anyone else.
	linkedMoney *string
	money       *moneyLink
	// linkedGuests are the contacts coming, the first added first, whoever
	// may see them; guests is those the reader may see, set by named.
	linkedGuests []int64
	guests       []home.SeenContact
}

// moneyLink is a project's budget category as a parent is sent it.
type moneyLink struct {
	ref  string
	gone bool
}

const projectColumns = `p.id, p.name, p.day, p.template_id, t.key, coalesce(t.day_means, 'on'), p.board_key,
	(SELECT pl.list_id FROM project_lists pl WHERE pl.project_id = p.id AND pl.is_tasks),
	coalesce((SELECT array_agg(pl.list_id ORDER BY pl.sort_order) FROM project_lists pl
	          WHERE pl.project_id = p.id AND pl.put_away_at IS NULL), '{}'),
	coalesce((SELECT array_agg(pl.list_id ORDER BY pl.put_away_at, pl.list_id) FROM project_lists pl
	          WHERE pl.project_id = p.id AND pl.put_away_at IS NOT NULL), '{}'),
	p.state, p.is_for_everyone, p.start_time, p.end_time, p.dinner, p.dinner_day,
	coalesce((SELECT array_agg(pp.person_id ORDER BY pp.person_id) FROM project_people pp WHERE pp.project_id = p.id), '{}'),
	coalesce((SELECT array_agg(pg.series_id ORDER BY pg.added_at, pg.series_id) FROM project_goals pg WHERE pg.project_id = p.id), '{}'),
	(SELECT pm.category_ref FROM project_money pm WHERE pm.project_id = p.id),
	coalesce((SELECT array_agg(pg.contact_id ORDER BY pg.added_at, pg.contact_id) FROM project_guests pg WHERE pg.project_id = p.id), '{}')`

const projectFrom = ` FROM projects p LEFT JOIN project_templates t ON t.id = p.template_id`

func scanProject(row store.Row) (projectRow, error) {
	var p projectRow
	var ids, away []int64
	err := row.Scan(&p.id, &p.name, &p.day, &p.templateID, &p.templateKey, &p.dayMeans, &p.boardKey, &p.listID,
		&ids, &away, &p.state, &p.isForEveryone, &p.startTime, &p.endTime, &p.dinner, &p.dinnerDay, &p.personIDs,
		&p.linkedGoals, &p.linkedMoney, &p.linkedGuests)
	if err != nil {
		return p, err
	}
	p.lists = make([]projectList, len(ids))
	for i, id := range ids {
		p.lists[i] = projectList{id: id, isTasks: id == p.listID}
	}
	p.putAway = make([]projectList, len(away))
	for i, id := range away {
		p.putAway[i] = projectList{id: id}
	}
	return p, nil
}

// listProjects is every project, going first, each by its day, those with
// none last.
func listProjects(ctx context.Context, q store.Querier) ([]projectRow, error) {
	return store.QueryAll(ctx, q, "list projects", scanProject,
		`SELECT `+projectColumns+projectFrom+` ORDER BY p.state = 'over', p.day NULLS LAST, p.id`)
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
	day           *dates.Date
	templateID    int64
	boardKey      string
	listID        int64
	isForEveryone bool
	startTime     *dates.TimeOfDay
	endTime       *dates.TimeOfDay
	// dinner is what came of asking for one, nil when nobody asked.
	dinner *string
	// dinnerDay is the night it was planned for, with a dinner planned or
	// kept.
	dinnerDay *dates.Date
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
		INSERT INTO projects (id, name, day, template_id, board_key, is_for_everyone, made_by_id, created_at,
		                      start_time, end_time, dinner, dinner_day)
		OVERRIDING SYSTEM VALUE
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, 0), $8, $9, $10, $11, $12)`,
		p.id, p.name, p.day, p.templateID, p.boardKey, p.isForEveryone, p.madeBy, tx.Now(),
		p.startTime, p.endTime, p.dinner, p.dinnerDay)
	if err != nil {
		return err
	}
	err = store.ExecOne(ctx, tx, "link project tasks list", `
		INSERT INTO project_lists (project_id, list_id, sort_order, is_tasks) VALUES ($1, $2, 0, TRUE)`, p.id, p.listID)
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

// projectHead is a project's name, day and hours as a change leaves them.
type projectHead struct {
	name      string
	day       *dates.Date
	startTime *dates.TimeOfDay
	endTime   *dates.TimeOfDay
}

// updateProjectHead writes a project's name, day and hours as given.
func updateProjectHead(ctx context.Context, tx store.Tx, id int64, h *projectHead) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("update project %d", id), `
		UPDATE projects SET name = $2, day = $3, start_time = $4, end_time = $5 WHERE id = $1`,
		id, h.name, h.day, h.startTime, h.endTime)
}

// projectList is one of a project's lists.
type projectList struct {
	id      int64
	name    string
	isTasks bool
}

// linkProjectList keeps a list as the project's last.
func linkProjectList(ctx context.Context, tx store.Tx, projectID, listID int64) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("link list %d to project %d", listID, projectID), `
		INSERT INTO project_lists (project_id, list_id, sort_order, is_tasks)
		SELECT $1, $2, coalesce(max(sort_order), 0) + 1, FALSE FROM project_lists WHERE project_id = $1`,
		projectID, listID)
}

// putAwayProjectList marks a list in use that is not the tasks list put
// away, or store.ErrNotFound.
func putAwayProjectList(ctx context.Context, tx store.Tx, projectID, listID int64) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("put away list %d of project %d", listID, projectID), `
		UPDATE project_lists SET put_away_at = $3
		WHERE project_id = $1 AND list_id = $2 AND NOT is_tasks AND put_away_at IS NULL`, projectID, listID, tx.Now())
}

// bringBackProjectList clears a put-away list's mark and puts it after the
// project's others, or store.ErrNotFound.
func bringBackProjectList(ctx context.Context, tx store.Tx, projectID, listID int64) error {
	return store.ExecOne(ctx, tx, fmt.Sprintf("bring back list %d of project %d", listID, projectID), `
		UPDATE project_lists SET put_away_at = NULL,
		       sort_order = (SELECT max(sort_order) + 1 FROM project_lists WHERE project_id = $1)
		WHERE project_id = $1 AND list_id = $2 AND put_away_at IS NOT NULL`, projectID, listID)
}

// linkGoal links a project to a goal series; linking it again changes
// nothing. store.ErrReferenced when the series is not there.
func linkGoal(ctx context.Context, q store.Querier, projectID, seriesID int64, at time.Time) error {
	return store.Exec(ctx, q, fmt.Sprintf("link project %d to goal %d", projectID, seriesID), `
		INSERT INTO project_goals (project_id, series_id, added_at) VALUES ($1, $2, $3)
		ON CONFLICT (project_id, series_id) DO NOTHING`, projectID, seriesID, at)
}

// unlinkGoal drops a project's link to a goal series. store.ErrNotFound when
// it had none.
func unlinkGoal(ctx context.Context, q store.Querier, projectID, seriesID int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("unlink project %d from goal %d", projectID, seriesID), `
		DELETE FROM project_goals WHERE project_id = $1 AND series_id = $2`, projectID, seriesID)
}

// linkGuest adds a contact coming to a project; adding it again changes
// nothing.
func linkGuest(ctx context.Context, q store.Querier, projectID, contactID int64, at time.Time) error {
	return store.Exec(ctx, q, fmt.Sprintf("add guest %d to project %d", contactID, projectID), `
		INSERT INTO project_guests (project_id, contact_id, added_at) VALUES ($1, $2, $3)
		ON CONFLICT (project_id, contact_id) DO NOTHING`, projectID, contactID, at)
}

// unlinkGuest takes a contact off a project. store.ErrNotFound when it was
// not coming.
func unlinkGuest(ctx context.Context, q store.Querier, projectID, contactID int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("take guest %d off project %d", contactID, projectID), `
		DELETE FROM project_guests WHERE project_id = $1 AND contact_id = $2`, projectID, contactID)
}

// projectsWithGuest is every project a contact is coming to, the going
// first, by day.
func projectsWithGuest(ctx context.Context, q store.Querier, contactID int64) ([]projectRow, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("projects of guest %d", contactID), scanProject,
		`SELECT `+projectColumns+projectFrom+`
		WHERE EXISTS (SELECT 1 FROM project_guests g WHERE g.project_id = p.id AND g.contact_id = $1)
		ORDER BY p.state = 'over', p.day NULLS LAST, p.id`, contactID)
}

// setProjectMoney links a project to a budget category, in place of any it
// had.
func setProjectMoney(ctx context.Context, q store.Querier, projectID int64, ref string, at time.Time) error {
	return store.Exec(ctx, q, fmt.Sprintf("link project %d to a budget category", projectID), `
		INSERT INTO project_money (project_id, category_ref, added_at) VALUES ($1, $2, $3)
		ON CONFLICT (project_id) DO UPDATE SET category_ref = EXCLUDED.category_ref, added_at = EXCLUDED.added_at`,
		projectID, ref, at)
}

// clearProjectMoney drops a project's budget category. store.ErrNotFound
// when it had none.
func clearProjectMoney(ctx context.Context, q store.Querier, projectID int64, ref string) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("clear project %d's budget category", projectID), `
		DELETE FROM project_money WHERE project_id = $1 AND category_ref = $2`, projectID, ref)
}

// projectsAmong is which of ids are projects.
func projectsAmong(ctx context.Context, q store.Querier, ids []int64) ([]int64, error) {
	return store.QueryAll(ctx, q, "projects among", scanID,
		`SELECT p.id FROM projects p WHERE p.id = ANY($1::bigint[]) ORDER BY p.id`, ids)
}
