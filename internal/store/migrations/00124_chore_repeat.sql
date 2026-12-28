-- Chores: one repeat rule (internal/dates/repeat) in place of a cadence. A
-- job that repeats has a rule and the day it starts from; a one-off has
-- neither. A tick says which time it was for (occurs_on): the due day, or for
-- a job due any day of its week or month the last day of it. period_start
-- stays the first day of that week, month or stretch of days.
--
-- The four cadences become: daily, every day; weekly, every week, on its day
-- or any day; monthly, every month, any day; once, no rule. starts_on is the
-- first day of the week (the month for monthly) the job was made in, in the
-- household's zone, or of its first tick if earlier, so every time it has
-- already been up for stays; with an interval of 1 it moves nothing else.
--
-- Down brings the cadence back as the nearest of the four: day to daily, week
-- to weekly on its lowest weekday or any day, month and year to monthly, no
-- rule to once. It loses a custom rule's interval, its other weekdays, a day
-- of the month and an end.

-- +goose Up
ALTER TABLE chore_jobs
  ADD COLUMN starts_on DATE NULL,
  ADD COLUMN repeat_every TEXT NULL CHECK (repeat_every IN ('day', 'week', 'month', 'year')),
  ADD COLUMN repeat_interval SMALLINT NULL CHECK (repeat_interval BETWEEN 1 AND 99),
  ADD COLUMN repeat_weekdays SMALLINT NULL CHECK (repeat_weekdays BETWEEN 1 AND 127),
  ADD COLUMN repeat_month_day SMALLINT NULL CHECK (repeat_month_day BETWEEN 1 AND 31),
  ADD COLUMN repeat_nth SMALLINT NULL CHECK (repeat_nth IN (1, 2, 3, 4, -1)),
  ADD COLUMN repeat_weekday SMALLINT NULL CHECK (repeat_weekday BETWEEN 1 AND 7),
  ADD COLUMN repeat_ends_on DATE NULL,
  ADD COLUMN repeat_count SMALLINT NULL CHECK (repeat_count BETWEEN 2 AND 730);

UPDATE chore_jobs j SET
  starts_on = date_trunc(CASE j.cadence WHEN 'monthly' THEN 'month' ELSE 'week' END, LEAST(
    (j.created_at AT TIME ZONE COALESCE((SELECT s.timezone FROM household_settings s WHERE s.id = 1), 'UTC'))::date,
    (SELECT MIN(t.period_start) FROM chore_ticks t WHERE t.job_id = j.id)))::date,
  repeat_every = CASE j.cadence WHEN 'daily' THEN 'day' WHEN 'weekly' THEN 'week' ELSE 'month' END,
  repeat_interval = 1,
  repeat_weekdays = CASE WHEN j.due_weekday IS NULL THEN NULL ELSE 1 << (j.due_weekday - 1) END
WHERE j.cadence <> 'once';

ALTER TABLE chore_jobs
  ADD CONSTRAINT chore_jobs_repeat_check CHECK (
    (repeat_every IS NULL) = (repeat_interval IS NULL)
    AND (repeat_every IS NULL) = (starts_on IS NULL)
    AND (repeat_every IS NOT NULL OR (repeat_weekdays IS NULL AND repeat_month_day IS NULL AND repeat_nth IS NULL
         AND repeat_weekday IS NULL AND repeat_ends_on IS NULL AND repeat_count IS NULL))),
  ADD CONSTRAINT chore_jobs_repeat_weekdays_week_check CHECK (repeat_weekdays IS NULL OR repeat_every = 'week'),
  ADD CONSTRAINT chore_jobs_repeat_month_check CHECK (
    (repeat_month_day IS NULL AND repeat_nth IS NULL) OR repeat_every = 'month'),
  ADD CONSTRAINT chore_jobs_repeat_day_or_nth_check CHECK (repeat_month_day IS NULL OR repeat_nth IS NULL),
  ADD CONSTRAINT chore_jobs_repeat_nth_weekday_check CHECK ((repeat_nth IS NULL) = (repeat_weekday IS NULL)),
  ADD CONSTRAINT chore_jobs_repeat_ends_check CHECK (repeat_ends_on IS NULL OR repeat_count IS NULL),
  ADD CONSTRAINT chore_jobs_repeat_ends_after_check CHECK (repeat_ends_on IS NULL OR repeat_ends_on >= starts_on),
  -- A one-off is a grab, and only a one-off has a day it is due.
  ADD CONSTRAINT chore_jobs_once_owner_check CHECK (repeat_every IS NOT NULL OR person_id IS NULL),
  ADD CONSTRAINT chore_jobs_due_on_once_check CHECK (due_on IS NULL OR repeat_every IS NULL);

-- A tick keeps every row: ticks carry stars and history. A job's cadence
-- could change while its ticks stayed, so a tick may come from an earlier
-- cadence. A tick whose period_start is a block start of the job's cadence now
-- (any day for daily, a Monday for weekly, the 1st for monthly) is that
-- block's tick and is for its due day: the weekday, or the block's last day
-- for any day. Every other tick is from an earlier cadence and is for its own
-- period_start. The key is (job_id, period_start, occurs_on), which the old
-- key (job_id, period_start) already makes unique whatever occurs_on is, so
-- this fill cannot collide on any table the old schema allowed. A tick is
-- found by its block and its day together, so a tick of an earlier rule never
-- stands for a time of the rule now, and a new tick never meets an old one.
ALTER TABLE chore_ticks ADD COLUMN occurs_on DATE NULL;
UPDATE chore_ticks t SET occurs_on = CASE
    WHEN j.cadence = 'weekly' AND t.period_start = date_trunc('week', t.period_start)::date
      THEN t.period_start + COALESCE(j.due_weekday - 1, 6)
    WHEN j.cadence = 'monthly' AND extract(day FROM t.period_start) = 1
      THEN (t.period_start + interval '1 month - 1 day')::date
    ELSE t.period_start
  END
FROM chore_jobs j WHERE j.id = t.job_id;
ALTER TABLE chore_ticks
  ALTER COLUMN occurs_on SET NOT NULL,
  DROP CONSTRAINT chore_ticks_job_period_key,
  ADD CONSTRAINT chore_ticks_occurs_check CHECK (occurs_on >= period_start),
  ADD CONSTRAINT chore_ticks_job_occurs_key UNIQUE (job_id, period_start, occurs_on);

ALTER TABLE chore_jobs
  DROP CONSTRAINT chore_jobs_weekday_cadence_check,
  DROP CONSTRAINT chore_jobs_once_check,
  DROP CONSTRAINT chore_jobs_due_on_cadence_check,
  DROP COLUMN cadence,
  DROP COLUMN due_weekday;

-- +goose Down
ALTER TABLE chore_jobs
  ADD COLUMN cadence TEXT NULL,
  ADD COLUMN due_weekday SMALLINT NULL CHECK (due_weekday BETWEEN 1 AND 7);

UPDATE chore_jobs SET
  cadence = CASE repeat_every WHEN 'day' THEN 'daily' WHEN 'week' THEN 'weekly' WHEN 'month' THEN 'monthly'
    WHEN 'year' THEN 'monthly' ELSE 'once' END,
  due_weekday = CASE WHEN repeat_weekdays IS NULL THEN NULL
    ELSE (SELECT min(d) FROM generate_series(1, 7) d WHERE repeat_weekdays & (1 << (d - 1)) <> 0) END;

-- The old key is (job_id, period_start), and a rule that comes round more
-- than once a block (Mon, Wed, Fri) has several ticks with one period_start.
-- No tick is dropped. Per job and period_start the tick with the earliest
-- occurs_on (then the lowest id) keeps it; each other, in order of job,
-- occurs_on and id, moves to its occurs_on or ticked_on, whichever is first,
-- or the nearest day before that no tick of the job has as its period_start
-- (never after, as ticked_on >= period_start). Its day and stars stay.
ALTER TABLE chore_ticks
  DROP CONSTRAINT chore_ticks_job_occurs_key,
  DROP CONSTRAINT chore_ticks_occurs_check;
-- +goose StatementBegin
DO $$
DECLARE
  r record;
  d date;
BEGIN
  FOR r IN
    SELECT t.id, t.job_id, t.occurs_on, t.ticked_on FROM chore_ticks t
    WHERE EXISTS (SELECT 1 FROM chore_ticks k WHERE k.job_id = t.job_id AND k.period_start = t.period_start
                  AND (k.occurs_on, k.id) < (t.occurs_on, t.id))
    ORDER BY t.job_id, t.occurs_on, t.id
  LOOP
    d := LEAST(r.occurs_on, r.ticked_on);
    WHILE EXISTS (SELECT 1 FROM chore_ticks k WHERE k.job_id = r.job_id AND k.period_start = d AND k.id <> r.id) LOOP
      d := d - 1;
    END LOOP;
    UPDATE chore_ticks SET period_start = d WHERE id = r.id;
  END LOOP;
END
$$;
-- +goose StatementEnd

ALTER TABLE chore_ticks
  ADD CONSTRAINT chore_ticks_job_period_key UNIQUE (job_id, period_start),
  DROP COLUMN occurs_on;

ALTER TABLE chore_jobs
  DROP CONSTRAINT chore_jobs_due_on_once_check,
  DROP CONSTRAINT chore_jobs_once_owner_check,
  DROP CONSTRAINT chore_jobs_repeat_ends_after_check,
  DROP CONSTRAINT chore_jobs_repeat_ends_check,
  DROP CONSTRAINT chore_jobs_repeat_nth_weekday_check,
  DROP CONSTRAINT chore_jobs_repeat_day_or_nth_check,
  DROP CONSTRAINT chore_jobs_repeat_month_check,
  DROP CONSTRAINT chore_jobs_repeat_weekdays_week_check,
  DROP CONSTRAINT chore_jobs_repeat_check,
  ALTER COLUMN cadence SET NOT NULL,
  ADD CONSTRAINT chore_jobs_cadence_check CHECK (cadence IN ('daily', 'weekly', 'monthly', 'once')),
  ADD CONSTRAINT chore_jobs_weekday_cadence_check CHECK (due_weekday IS NULL OR cadence = 'weekly'),
  ADD CONSTRAINT chore_jobs_once_check CHECK (cadence <> 'once' OR person_id IS NULL),
  ADD CONSTRAINT chore_jobs_due_on_cadence_check CHECK (due_on IS NULL OR cadence = 'once'),
  DROP COLUMN repeat_count,
  DROP COLUMN repeat_ends_on,
  DROP COLUMN repeat_weekday,
  DROP COLUMN repeat_nth,
  DROP COLUMN repeat_month_day,
  DROP COLUMN repeat_weekdays,
  DROP COLUMN repeat_interval,
  DROP COLUMN repeat_every,
  DROP COLUMN starts_on;
