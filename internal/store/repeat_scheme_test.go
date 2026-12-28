package store_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// repeatColumns is the one shape a repeat rule (internal/dates/repeat) takes
// in a table: every table with repeat_every has exactly these, typed and
// nullable like this.
var repeatColumns = []string{
	"repeat_count smallint",
	"repeat_ends_on date",
	"repeat_every text",
	"repeat_interval smallint",
	"repeat_month_day smallint",
	"repeat_nth smallint",
	"repeat_weekday smallint",
	"repeat_weekdays smallint",
	"starts_on date",
}

// repeatChecks are the CHECKs on those columns, named with the table in
// place of <t>, as Postgres writes them back.
var repeatChecks = []string{
	`<t>_repeat_check: CHECK ((((repeat_every IS NULL) = (repeat_interval IS NULL)) AND ((repeat_every IS NULL) = (starts_on IS NULL)) AND ((repeat_every IS NOT NULL) OR ((repeat_weekdays IS NULL) AND (repeat_month_day IS NULL) AND (repeat_nth IS NULL) AND (repeat_weekday IS NULL) AND (repeat_ends_on IS NULL) AND (repeat_count IS NULL)))))`,
	`<t>_repeat_count_check: CHECK (((repeat_count >= 2) AND (repeat_count <= 730)))`,
	`<t>_repeat_day_or_nth_check: CHECK (((repeat_month_day IS NULL) OR (repeat_nth IS NULL)))`,
	`<t>_repeat_ends_after_check: CHECK (((repeat_ends_on IS NULL) OR (repeat_ends_on >= starts_on)))`,
	`<t>_repeat_ends_check: CHECK (((repeat_ends_on IS NULL) OR (repeat_count IS NULL)))`,
	`<t>_repeat_every_check: CHECK ((repeat_every = ANY (ARRAY['day'::text, 'week'::text, 'month'::text, 'year'::text])))`,
	`<t>_repeat_interval_check: CHECK (((repeat_interval >= 1) AND (repeat_interval <= 99)))`,
	`<t>_repeat_month_check: CHECK ((((repeat_month_day IS NULL) AND (repeat_nth IS NULL)) OR (repeat_every = 'month'::text)))`,
	`<t>_repeat_month_day_check: CHECK (((repeat_month_day >= 1) AND (repeat_month_day <= 31)))`,
	`<t>_repeat_nth_check: CHECK ((repeat_nth = ANY (ARRAY[1, 2, 3, 4, '-1'::integer])))`,
	`<t>_repeat_nth_weekday_check: CHECK (((repeat_nth IS NULL) = (repeat_weekday IS NULL)))`,
	`<t>_repeat_weekday_check: CHECK (((repeat_weekday >= 1) AND (repeat_weekday <= 7)))`,
	`<t>_repeat_weekdays_check: CHECK (((repeat_weekdays >= 1) AND (repeat_weekdays <= 127)))`,
	`<t>_repeat_weekdays_week_check: CHECK (((repeat_weekdays IS NULL) OR (repeat_every = 'week'::text)))`,
}

// TestEveryRepeatRuleHasOneShape reads every table that keeps a repeat rule
// and wants the same columns and the same CHECKs on each, so a rule read by
// one module reads the same in the next.
func TestEveryRepeatRuleHasOneShape(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	tables, err := db.RowsForTest(t.Context(), `
		SELECT table_name::text FROM information_schema.columns
		WHERE table_schema = 'public' AND column_name = 'repeat_every' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) == 0 {
		t.Fatal("no table keeps a repeat rule: the test is not seeing the schema")
	}
	for _, row := range tables {
		table := row[0]
		t.Run(table, func(t *testing.T) {
			t.Parallel()
			cols, err := db.RowsForTest(t.Context(), `
				SELECT column_name::text || ' ' || data_type::text || CASE WHEN is_nullable = 'YES' THEN '' ELSE ' not null' END
				FROM information_schema.columns
				WHERE table_schema = 'public' AND table_name = $1
				  AND (column_name LIKE 'repeat\_%' OR column_name = 'starts_on')
				ORDER BY column_name`, table)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := joined(cols, ""), strings.Join(repeatColumns, "\n"); got != want {
				t.Errorf("columns:\n%s\nwant:\n%s", got, want)
			}
			checks, err := db.RowsForTest(t.Context(), `
				SELECT conname::text || ': ' || pg_get_constraintdef(oid)
				FROM pg_constraint
				WHERE conrelid = $1::regclass AND contype = 'c' AND conname LIKE '%\_repeat\_%'`, table)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := joined(checks, table), strings.Join(repeatChecks, "\n"); got != want {
				t.Errorf("checks:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// joined sorts the rows' first column, with the table name put back as <t>.
func joined(rows [][]string, table string) string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		line := r[0]
		if table != "" {
			line = strings.ReplaceAll(line, table+"_", "<t>_")
		}
		out = append(out, line)
	}
	sort.Strings(out)
	return strings.Join(out, "\n")
}
