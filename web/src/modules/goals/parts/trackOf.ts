import { shortDay } from '@/lib/dates';
import { countOf } from '@/lib/words';
import type { Goal, GoalTrack } from '@/lib/wire';

/**
The number a tile shows: the reader's own when the goal is tracked by each, else the first.
*/
export function trackOf(goal: Pick<Goal, 'tracks'>, personId?: number): GoalTrack | undefined {
  return goal.tracks.find((track) => track.personId === personId) ?? goal.tracks[0];
}

/**
The number a tile shows, or for a goal the server counts nothing for (a countdown to a date) a bare one that only says how long is left, so the goal still gets a tile. A goal everyone has left, which sends no tracks when each person was tracked apart, says the day it ended, quietly, as its tracks would, and no days to go.
*/
export function trackOrBare(goal: Goal, personId: number | undefined): GoalTrack {
  const own = trackOf(goal, personId);
  if (own) return own;
  const days = goal.daysLeft;
  return {
    trackId: 0,
    health: 'none',
    healthLabel: goal.endedOn === undefined ? '' : `Ended ${shortDay(goal.endedOn)}`,
    tone: goal.endedOn === undefined ? 'calm' : 'quiet',
    standing:
      days === undefined || goal.endedOn !== undefined ? '' : `${countOf(days, 'day')} to go`,
    standingInWords: '',
    hasReachedTarget: false,
    cells: [],
    series: [],
    can: { canLog: false, logPersonIds: [] },
  };
}

/**
The track a list shows: the goal's own, or for a goal everyone has left that sends none, the bare one that says the day it ended.
*/
export function listedTrack(goal: Goal): GoalTrack | undefined {
  return trackOf(goal) ?? (goal.endedOn === undefined ? undefined : trackOrBare(goal, undefined));
}
