import type { Goal, GoalTrack } from '@/lib/wire';

/**
The number a tile shows: the reader's own when the goal is tracked by each, else the first.
*/
export function trackOf(goal: Goal, personId: number | undefined): GoalTrack | undefined {
  return goal.tracks.find((track) => track.personId === personId) ?? goal.tracks[0];
}
