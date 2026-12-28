-- To-dos: one repeat rule (internal/dates/repeat), the same columns chores
-- have. A to-do that repeats has a rule, the day it starts from and a day it
-- is due. When it is ticked, the done row stays as it is and the next one is
-- made, due on the rule's next day; follows_id points the new row at the one
-- it came from, so taking the tick back takes the new row away again.
-- is_as_made is true on that new row until anything changes it, so a take
-- back removes only a row nobody has moved or edited since.
--
-- No to-do repeats yet, so Up fills nothing and Down loses only the rules.

-- +goose Up
ALTER TABLE tasks
  ADD COLUMN starts_on DATE NULL,
  ADD COLUMN repeat_every TEXT NULL CHECK (repeat_every IN ('day', 'week', 'month', 'year')),
  ADD COLUMN repeat_interval SMALLINT NULL CHECK (repeat_interval BETWEEN 1 AND 99),
  ADD COLUMN repeat_weekdays SMALLINT NULL CHECK (repeat_weekdays BETWEEN 1 AND 127),
  ADD COLUMN repeat_month_day SMALLINT NULL CHECK (repeat_month_day BETWEEN 1 AND 31),
  ADD COLUMN repeat_nth SMALLINT NULL CHECK (repeat_nth IN (1, 2, 3, 4, -1)),
  ADD COLUMN repeat_weekday SMALLINT NULL CHECK (repeat_weekday BETWEEN 1 AND 7),
  ADD COLUMN repeat_ends_on DATE NULL,
  ADD COLUMN repeat_count SMALLINT NULL CHECK (repeat_count BETWEEN 2 AND 730),
  ADD COLUMN follows_id BIGINT NULL UNIQUE REFERENCES tasks (id) ON DELETE SET NULL,
  ADD COLUMN is_as_made BOOLEAN NOT NULL DEFAULT false,
  ADD CONSTRAINT tasks_repeat_check CHECK (
    (repeat_every IS NULL) = (repeat_interval IS NULL)
    AND (repeat_every IS NULL) = (starts_on IS NULL)
    AND (repeat_every IS NOT NULL OR (repeat_weekdays IS NULL AND repeat_month_day IS NULL AND repeat_nth IS NULL
         AND repeat_weekday IS NULL AND repeat_ends_on IS NULL AND repeat_count IS NULL))),
  ADD CONSTRAINT tasks_repeat_weekdays_week_check CHECK (repeat_weekdays IS NULL OR repeat_every = 'week'),
  ADD CONSTRAINT tasks_repeat_month_check CHECK (
    (repeat_month_day IS NULL AND repeat_nth IS NULL) OR repeat_every = 'month'),
  ADD CONSTRAINT tasks_repeat_day_or_nth_check CHECK (repeat_month_day IS NULL OR repeat_nth IS NULL),
  ADD CONSTRAINT tasks_repeat_nth_weekday_check CHECK ((repeat_nth IS NULL) = (repeat_weekday IS NULL)),
  ADD CONSTRAINT tasks_repeat_ends_check CHECK (repeat_ends_on IS NULL OR repeat_count IS NULL),
  ADD CONSTRAINT tasks_repeat_ends_after_check CHECK (repeat_ends_on IS NULL OR repeat_ends_on >= starts_on),
  -- A to-do that repeats is always due on a day.
  ADD CONSTRAINT tasks_due_when_repeating_check CHECK (repeat_every IS NULL OR due_on IS NOT NULL),
  ADD CONSTRAINT tasks_follows_self_check CHECK (follows_id <> id);

-- +goose Down
ALTER TABLE tasks
  DROP COLUMN is_as_made,
  DROP COLUMN follows_id,
  DROP COLUMN repeat_count,
  DROP COLUMN repeat_ends_on,
  DROP COLUMN repeat_weekday,
  DROP COLUMN repeat_nth,
  DROP COLUMN repeat_month_day,
  DROP COLUMN repeat_weekdays,
  DROP COLUMN repeat_interval,
  DROP COLUMN repeat_every,
  DROP COLUMN starts_on;
