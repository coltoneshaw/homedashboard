-- +goose Up
-- A goal's series is the run of goals it belongs to: the first, and each that
-- repeats it or replaced it. It had no row: its id was the first goal's id,
-- worked out by walking continues_goal_id. Now it is a row, and it holds the
-- container the whole series stands in, so a series cannot be split across
-- containers: the foreign key below refuses it, and a move is one UPDATE of
-- the series row, which the goals follow.
--
-- Every series already there keeps the first goal's id as its id, so what is
-- saved against it stays valid: a tile (goals.goal:<id>), a visibility rule
-- (goals.goal.<id>), a line in the person log and a board key.
CREATE TABLE goal_series (
  id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  container_id BIGINT NOT NULL REFERENCES goal_containers (id),
               -- No ON DELETE: a container that holds a series cannot be deleted
  CONSTRAINT goal_series_container_key UNIQUE (id, container_id)
);

ALTER TABLE goals ADD COLUMN series_id BIGINT NULL;

-- Each goal's series is the first goal it walks back to. A series that is
-- split today stands in the container of its newest goal, which is its
-- highest goal id, archived and closed included: the same newest Goals reads
-- a series' place by (goals.Things).
--
-- This DOES change what a reader sees for a series that is split today.
-- Until now each goal was read by its own container, and only the person log
-- and Admin used the newest goal's. After this, every goal of the series is
-- read by the newest goal's container: an earlier goal that stood in a
-- container hidden from a reader becomes visible to whoever sees the newest
-- goal's container (its page, its entries, its history in the series and its
-- place before the newest goal), and an earlier goal in a container a reader
-- saw is hidden from them if the newest goal's container is hidden. A rule on
-- the series itself decides over both containers, so such a series is
-- unchanged. The owner chose to join into the newest goal's container.
WITH RECURSIVE walk (id, root) AS (
  SELECT id, id FROM goals WHERE continues_goal_id IS NULL
  UNION ALL
  SELECT g.id, w.root FROM goals g JOIN walk w ON g.continues_goal_id = w.id
)
UPDATE goals SET series_id = walk.root FROM walk WHERE goals.id = walk.id;

INSERT INTO goal_series (id, container_id) OVERRIDING SYSTEM VALUE
SELECT g.series_id, newest.container_id
FROM (SELECT DISTINCT series_id FROM goals) g
JOIN goals newest ON newest.id = (SELECT max(id) FROM goals WHERE series_id = g.series_id);

-- The series table's own ids carry on past every goal id ever issued, not only
-- the highest surviving first goal: a rule, a tile or a log line saved against
-- a goal that was deleted still names its id, and a new series must never take
-- it. pg_sequence_last_value is NULL for a sequence never used.
SELECT setval(pg_get_serial_sequence('goal_series', 'id'), GREATEST(t.top, 1), t.top > 0)
FROM (SELECT GREATEST(COALESCE((SELECT max(id) FROM goal_series), 0),
                      COALESCE(pg_sequence_last_value(pg_get_serial_sequence('goals', 'id')::regclass), 0)) AS top) t;

-- Join the series that were split into the container of the newest goal.
UPDATE goals SET container_id = s.container_id
FROM goal_series s WHERE goals.series_id = s.id AND goals.container_id <> s.container_id;

ALTER TABLE goals ALTER COLUMN series_id SET NOT NULL;
ALTER TABLE goals ADD CONSTRAINT goals_series_fkey
  FOREIGN KEY (series_id, container_id) REFERENCES goal_series (id, container_id) ON UPDATE CASCADE;
CREATE INDEX goals_series_idx ON goals (series_id);

-- +goose Down
-- Drops the key, the column and the table. A series that Up joined stays
-- joined: it was split by a fault the owner chose to mend, and a roll back
-- must not bring back a goal shown to people its container hides it from.
ALTER TABLE goals DROP CONSTRAINT goals_series_fkey;
DROP INDEX goals_series_idx;
ALTER TABLE goals DROP COLUMN series_id;
DROP TABLE goal_series;
