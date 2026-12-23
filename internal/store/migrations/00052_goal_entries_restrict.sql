-- +goose Up
-- A goal with any entry at all, voided or not, cannot be deleted: the goal's
-- own rows (tracks, steps, people) cascade with it, and the entries refuse.
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_track_fkey;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_track_fkey FOREIGN KEY (track_id, goal_id)
  REFERENCES goal_tracks (id, goal_id) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_track_fkey;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_track_fkey FOREIGN KEY (track_id, goal_id)
  REFERENCES goal_tracks (id, goal_id) ON DELETE CASCADE;
