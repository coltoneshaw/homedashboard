# SQL: tables and queries

How every table is shaped and every query is written, so a module's storage reads like the platform's. Two tests in `internal/store/scheme_test.go` hold the store to it: one reads the schema the migrations make, the other the store's source. Nothing registers with them; a new table or query is checked the day it lands.

There is no ORM and no query builder. SQL is written by hand, by whoever owns the table, in one shape, and run through one set of helpers.

## 1. Where things go

| What | Where |
|---|---|
| A table | a new `internal/store/migrations/0000N_name.sql`, with a Down that runs with rows present. One numbered sequence for the whole app |
| A module's queries | `internal/<module>/queries.go`, in the module's own package |
| The platform's queries (people, devices, sessions, notices, boards, settings) | `internal/store/<area>.go`, as methods on `*store.DB` |
| How any of them reach the database | the helpers in `internal/store/query.go`, and nothing else |
| The types a query returns | beside the query. They never go on the wire; a handler turns them into `internal/wire` types |

A module reads and writes only its own tables. What it needs from another module it asks that module for (the interfaces in `internal/home`), and what it needs from the platform it asks the store for (`db.PersonGet`), never with a JOIN.

A module may reference another module's row only from a link table of its own, with `ON DELETE CASCADE` to the owner's id. It never reads or joins the owner's table: it asks the owner which of its links the reader may see, through a seam in `internal/home`. The cascade means the owner deletes its row without knowing who links to it, and no dead link is left to count against a cap. The first case is `project_goals.series_id`, which references `goal_series` and is read through `home.GoalSeer`. Where the owner's row cannot take a key (Money keeps a row for each month), the link stores the owner's outside ref with no foreign key, and the owner's seam reports a link whose row is gone (`project_money.category_ref`, read through `home.MoneySeer`).

A module cannot run SQL any other way: the pool is private to `store`, a `store.Querier` can only be made there, and a test refuses a package that imports the database driver.

## 2. Tables

Rules marked ✓ are checked by `TestEveryTableFollowsTheScheme`.

| Rule | Why |
|---|---|
| ✓ Names are `lower_snake_case`. A table is plural and starts with its module: `chores`, `chore_completions` | one glance says whose a table is |
| ✓ Every table has a `PRIMARY KEY` | |
| ✓ `id` is `BIGINT GENERATED ALWAYS AS IDENTITY`. A table that only ever has one row is `id SMALLINT PRIMARY KEY CHECK (id = 1)` | nobody picks an id |
| ✓ A `BIGINT ..._id` column `REFERENCES` its table, and a column that references one is named `..._id` or `..._key` | |
| Every reference says what happens on delete: `CASCADE` for what cannot outlive its owner, `SET NULL` for history that should, nothing for "refuse" (the store answers `ErrReferenced`) | deleting a person is decided in the schema, once |
| ✓ An instant is `TIMESTAMPTZ` named `..._at` or `..._until`. A calendar day is `DATE` (never named `..._at`). A time of day is `TIME` | |
| No column defaults to `now()`: the store binds its clock's time into every write (section 4) | a test with a fixed clock and the rows agree |
| ✓ Words are `TEXT` with a `CHECK`: a length, a pattern, or a list of values. Never `VARCHAR`. A `..._hash` is the exception | the schema refuses what the API refuses |
| A choice from a list is `TEXT` with `CHECK (kind IN (...))`, not a Postgres enum | adding a value is one migration, not two |
| ✓ A yes-or-no is `BOOLEAN NOT NULL` | a third answer is a kind, not a NULL |
| ✓ An amount is whole units in an `INT` or `BIGINT` (cents, grams, minutes), never `NUMERIC` or a float | no rounding, and the wire says cents (`spentCents`, `limitCents`) |
| ✓ JSON is `JSONB`, with a `CHECK` on its size and, where it must be an object, on `jsonb_typeof` | |
| A row a parent orders by hand has `sort_order INT NOT NULL DEFAULT 0`; lists order by `sort_order, id` | every list has one stable order |
| A row that is retired but kept has `..._at` saying when (`revoked_at`, `cleared_at`, `ended_at`), and a partial unique index `WHERE ..._at IS NULL` where a live name must be unique | history is kept without blocking reuse |
| ✓ An index made by hand is `<table>_<what>_idx`, or `_key` when unique | |
| A row has `created_at`, and `updated_at` if it can change | |
| A row made against a stand-in for an outside system has `stand_in BOOLEAN NOT NULL DEFAULT FALSE` (`integration_accounts`), so it is never taken for a real one | a stand-in's token must not reach the real system, nor a real one the stand-in |

Every invariant goes in the schema as well as in the API's validation tags. `TestFoundationSchemaRefusesBadRows` is the pattern for proving it: insert the bad row, expect the refusal.

A migration that has shipped is never edited. A change is a new one.

## 3. Queries

Rules marked ✓ are checked by `TestEveryQueryGoesThroughTheHelpers`, which reads every package.

**Per table:** the row type, one `...Columns` constant, one `scan...` function taking a `store.Row`, then one function per query.

**Every query is one of four shapes** ✓, each a helper in `internal/store/query.go`. A helper takes what it is doing in the words its error will carry, and returns the error already mapped and wrapped as `store: <what>: ...`. A function that uses one has no error handling of its own.

| Helper | For | No row is |
|---|---|---|
| `store.QueryOne(ctx, q, what, scan, sql, args...)` | a get; an `INSERT` or `UPDATE` with `RETURNING` | `store.ErrNotFound` |
| `store.QueryAll(ctx, q, what, scan, sql, args...)` | a list | an empty list, never nil |
| `store.ExecOne(ctx, q, what, sql, args...)` | an `UPDATE` or `DELETE` that must find its row | `store.ErrNotFound` |
| `store.Exec(ctx, q, what, sql, args...)` | a write that may match any number (`store.ExecCount` when the number matters) | fine |

`q` is a `store.Querier`: the `*store.DB` a service was given (`s.deps.DB`), or the `store.Tx` inside `db.InTx`. A query function takes one as its second argument, so the same function works alone or as a step in a transaction. `store.Value[int]` is the scan function for a single column (a count, a sum).

**The rest of the scheme:**

- ✓ Columns are named, through the table's `...Columns` constant. Never `SELECT *` or `RETURNING *`: a column added later must not change what an old query reads.
- A write returns the row it wrote (`RETURNING` the columns), so a handler never reads back.
- Values are always parameters (`$1`). SQL is never built from a value.
- Names are the verb then the thing, unexported in a module (`listChores`, `getChore`, `createChore`, `updateChore`, `deleteChore`). The platform's, which other packages call, are methods named the thing then the verb (`db.PersonGet`).
- A list always has an `ORDER BY` that ends in `id`, so two equal rows never swap.
- A filter a caller may leave out is a nullable parameter, not a second query: `WHERE ($1::bigint IS NULL OR person_id = $1)`. A range of days is `day BETWEEN $2 AND $3`, both ends included, as `kit.DayRange` hands them over.
- The only errors that come back are `store.ErrNotFound`, `store.ErrConflict` (a unique constraint) and `store.ErrReferenced` (a foreign key). `kit.Fail` turns them into 404 and 409; `kit.When` gives one the module's own sentence. No driver error and no Postgres code gets out.

## 4. Time and transactions

- ✓ No SQL asks Postgres for the time (`now()`, `CURRENT_DATE`). A query that writes or compares a time takes it as an argument, and the caller passes its clock's (`s.deps.Clock.Now()`; `db.Now()` is the same clock). `TestNoSQLAsksPostgresForTheTime` checks every package.
- Several writes that must happen together go in `s.deps.DB.InTx(ctx, func(tx store.Tx) error { ... })`, passing `tx` to each query function. An error returned from the function rolls all of it back.
- Two writers to one row take turns by locking it first (`SELECT ... FOR UPDATE`, or updating the row that owns the count), as the star bank and the PIN throttle do.

## 5. A table, start to finish

The migration:

```sql
-- +goose Up
CREATE TABLE chores (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    cadence    TEXT        NOT NULL CHECK (cadence IN ('weekly', 'monthly')),
    person_id  BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    stars      INT         NOT NULL DEFAULT 1 CHECK (stars BETWEEN 0 AND 20),
    sort_order INT         NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX chores_person_idx ON chores (person_id);

-- +goose Down
DROP TABLE chores;
```

Its queries, `internal/chores/queries.go`:

```go
package chores

type chore struct {
	ID        int64
	Name      string
	Cadence   string
	PersonID  *int64
	Stars     int
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}

const choreColumns = `id, name, cadence, person_id, stars, sort_order, created_at, updated_at`

func scanChore(row store.Row) (chore, error) {
	var c chore
	err := row.Scan(&c.ID, &c.Name, &c.Cadence, &c.PersonID, &c.Stars, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// listChores returns the jobs in order: everyone's, or one person's.
func listChores(ctx context.Context, q store.Querier, personID *int64) ([]chore, error) {
	return store.QueryAll(ctx, q, "list chores", scanChore, `
		SELECT `+choreColumns+` FROM chores
		WHERE ($1::bigint IS NULL OR person_id = $1)
		ORDER BY sort_order, id`, personID)
}

// createChore adds a job. ErrReferenced when the person does not exist.
func createChore(ctx context.Context, q store.Querier, c chore, at time.Time) (chore, error) {
	return store.QueryOne(ctx, q, "create chore", scanChore, `
		INSERT INTO chores (name, cadence, person_id, stars, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING `+choreColumns,
		c.Name, c.Cadence, c.PersonID, c.Stars, c.SortOrder, at)
}

// deleteChore removes a job. ErrNotFound when there is no such job.
func deleteChore(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete chore %d", id), `DELETE FROM chores WHERE id = $1`, id)
}
```

And the handler that uses one:

```go
func (s *Service) create(ctx context.Context, in *createInput) (*choreOutput, error) {
	made, err := createChore(ctx, s.deps.DB, fromWire(in.Body), s.deps.Clock.Now())
	err = kit.When(err, store.ErrConflict, "There is already a job with that name.")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &choreOutput{Body: toWire(made)}, nil
}
```

`internal/themes/queries.go` is a real module's, with `queries_test.go` beside it: each query against a database of its own (`storetest.Open(t)`), including what the schema refuses. `internal/store/people.go` is the platform's equivalent.
