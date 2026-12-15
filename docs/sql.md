# SQL: tables and queries

How every table is shaped and every query is written, so a module's storage reads like the platform's. Two tests in `internal/store/scheme_test.go` hold the store to it: one reads the schema the migrations make, the other the store's source. Nothing registers with them; a new table or query is checked the day it lands.

There is no ORM and no query builder. SQL is written by hand, in one package, in one shape.

## 1. Where things go

| What | Where |
|---|---|
| A table | a new `internal/store/migrations/0000N_name.sql`, with a Down that runs with rows present |
| A module's queries | `internal/store/<module>.go`, as methods on `*store.DB` |
| The types a query returns | the same file. They never go on the wire; a handler turns them into `internal/wire` types |

A module reads and writes only its own tables. What it needs from another module it asks that module for (the interfaces in `internal/home`), never with a JOIN.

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
| ✓ An amount is whole units in an `INT` or `BIGINT` (cents, grams, minutes), never `NUMERIC` or a float | no rounding, and `wire.Money` is cents |
| ✓ JSON is `JSONB`, with a `CHECK` on its size and, where it must be an object, on `jsonb_typeof` | |
| A row a parent orders by hand has `sort_order INT NOT NULL DEFAULT 0`; lists order by `sort_order, id` | every list has one stable order |
| A row that is retired but kept has `..._at` saying when (`revoked_at`, `cleared_at`, `ended_at`), and a partial unique index `WHERE ..._at IS NULL` where a live name must be unique | history is kept without blocking reuse |
| ✓ An index made by hand is `<table>_<what>_idx`, or `_key` when unique | |
| A row has `created_at`, and `updated_at` if it can change | |

Every invariant goes in the schema as well as in the API's validation tags. `TestFoundationSchemaRefusesBadRows` is the pattern for proving it: insert the bad row, expect the refusal.

A migration that has shipped is never edited. A change is a new one.

## 3. Queries

Rules marked ✓ are checked by `TestEveryQueryGoesThroughTheHelpers`.

**One file per module, and in it, per table:** the row type, a `...Params` type for what a write takes, one `...Columns` constant, one `scan...` function, then the methods.

**Every query is one of four shapes** ✓, each a helper in `internal/store/query.go`. A helper takes what it is doing in the words its error will carry, and returns the error already mapped and wrapped as `store: <what>: ...`. A method that uses one has no error handling of its own.

| Helper | For | No row is |
|---|---|---|
| `queryOne(ctx, q, what, scan, sql, args...)` | a get; an `INSERT` or `UPDATE` with `RETURNING` | `ErrNotFound` |
| `queryAll(ctx, q, what, scan, sql, args...)` | a list | an empty list, never nil |
| `execOne(ctx, q, what, sql, args...)` | an `UPDATE` or `DELETE` that must find its row | `ErrNotFound` |
| `exec(ctx, q, what, sql, args...)` | a write that may match any number (`execCount` when the number matters) | fine |

`q` is `db.pool`, or `tx.tx` inside a transaction. `scanValue[int]` is the scan function for a single column (a count, a sum).

**The rest of the scheme:**

- ✓ Columns are named, through the table's `...Columns` constant. Never `SELECT *` or `RETURNING *`: a column added later must not change what an old query reads.
- A write returns the row it wrote (`RETURNING` the columns), so a handler never reads back.
- Values are always parameters (`$1`). SQL is never built from a value.
- Method names are the thing then the verb: `ChoreList`, `ChoreGet`, `ChoreCreate`, `ChoreUpdate`, `ChoreDelete`; `ChoreByName` for another way to find one.
- A list always has an `ORDER BY` that ends in `id`, so two equal rows never swap.
- A filter a caller may leave out is a nullable parameter, not a second query: `WHERE ($1::bigint IS NULL OR person_id = $1)`. A range of days is `day BETWEEN $2 AND $3`, both ends included, as `kit.DayRange` hands them over.
- The only errors that leave the store are `ErrNotFound`, `ErrConflict` (a unique constraint) and `ErrReferenced` (a foreign key), plus a module's own named ones. `kit.Fail` turns them into 404 and 409. No pgx error and no Postgres code gets out.

## 4. Time and transactions

- ✓ No SQL asks Postgres for the time (`now()`, `CURRENT_DATE`): bind `db.now()`. A `...Params` type carries a `CreatedAt` that seeds use to back-date, read with `db.timeOr`. `TestNoSQLAsksPostgresForTheTime` checks it.
- Several writes that must happen together go in `db.InTx`. A method that takes part in someone else's transaction ends in `Tx` and takes a `store.Tx`; it passes `tx.tx` to the helpers.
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

Its file, `internal/store/chores.go`:

```go
const choreColumns = `id, name, cadence, person_id, stars, sort_order, created_at, updated_at`

func scanChore(row pgx.Row) (Chore, error) {
	var c Chore
	err := row.Scan(&c.ID, &c.Name, &c.Cadence, &c.PersonID, &c.Stars, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// ChoreList returns the jobs in order: everyone's, or one person's.
func (db *DB) ChoreList(ctx context.Context, personID *int64) ([]Chore, error) {
	return queryAll(ctx, db.pool, "list chores", scanChore, `
		SELECT `+choreColumns+` FROM chores
		WHERE ($1::bigint IS NULL OR person_id = $1)
		ORDER BY sort_order, id`, personID)
}

// ChoreCreate adds a job. ErrReferenced when the person does not exist.
func (db *DB) ChoreCreate(ctx context.Context, p ChoreParams) (Chore, error) {
	return queryOne(ctx, db.pool, "create chore", scanChore, `
		INSERT INTO chores (name, cadence, person_id, stars, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING `+choreColumns,
		p.Name, p.Cadence, p.PersonID, p.Stars, p.SortOrder, db.timeOr(p.CreatedAt))
}

// ChoreDelete removes a job. ErrNotFound when there is no such job.
func (db *DB) ChoreDelete(ctx context.Context, id int64) error {
	return execOne(ctx, db.pool, fmt.Sprintf("delete chore %d", id), `DELETE FROM chores WHERE id = $1`, id)
}
```

`internal/store/people.go` is the full worked file, and `people_test.go` the tests to copy: each method against a real database, including what the schema refuses.
