import { countOf } from '@/lib/words';
import type { Goal, GoalTrack } from '@/lib/wire';

/**
The number a tile shows: the reader's own when the goal is tracked by each, else the first.
*/
export function trackOf(goal: Pick<Goal, 'tracks'>, personId?: number): GoalTrack | undefined {
  return goal.tracks.find((track) => track.personId === personId) ?? goal.tracks[0];
}

/**
The number a tile shows, or for a goal the server counts nothing for (a countdown to a date) a bare one that only says how long is left, so the goal still gets a tile.
*/
export function trackOrBare(goal: Goal, personId: number | undefined): GoalTrack {
  const own = trackOf(goal, personId);
  if (own) return own;
  const days = goal.daysLeft;
  return {
    trackId: 0,
    health: 'none',
    healthLabel: '',
    tone: 'calm',
    standing: days === undefined ? '' : `${countOf(days, 'day')} to go`,
    standingInWords: '',
    hasReachedTarget: false,
    cells: [],
    series: [],
    can: { canLog: false, logPersonIds: [] },
  };
}
