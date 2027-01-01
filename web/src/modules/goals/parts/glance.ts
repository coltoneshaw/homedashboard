import type { Goal, GoalTrack } from '@/lib/wire';
import { daysBetween, weekdayShortDay } from '@/lib/dates';
import { formatQuantity } from '@/lib/quantity';

/**
The one figure a glance tile shows, big, and its words beside it: the amount
so far ("3", "of 5 dinners"), or the number a countdown or checklist starts
its standing with ("21", "days to go"). Words alone when there is no number.
*/
export type GlanceFigure = { big: string; small: string } | { words: string };

/**
The figure of a goal's track for its glance tile.
*/
export function glanceFigure(goal: Goal, track: GoalTrack): GlanceFigure {
  const amounts = track.amounts;
  const isAmount =
    goal.shape !== 'steps' &&
    goal.shape !== 'date' &&
    !(
      goal.drawings[0] === 'number' &&
      (goal.unit.kind === 'money' || goal.unit.kind === 'percent')
    );
  if (isAmount && amounts?.currentMilli !== undefined) {
    return { big: formatQuantity(amounts.currentMilli, 0), small: amounts.beside ?? '' };
  }
  const spoken = /^(\d+)\s+(.+)$/.exec(track.standing);
  return spoken?.[1] && spoken[2]
    ? { big: spoken[1], small: spoken[2] }
    : { words: track.standing };
}

/**
How far along, 0 to 1: the server's fraction; for a checklist the steps done;
for a countdown the days gone of its span. Left out when none can be said.
*/
export function glanceAlong(goal: Goal, track: GoalTrack): number | undefined {
  let along: number | undefined;
  if (goal.shape === 'date') {
    const span = goal.dueOn ? daysBetween(goal.startOn, goal.dueOn) : 0;
    along = span > 0 && goal.daysLeft !== undefined ? 1 - goal.daysLeft / span : undefined;
  } else {
    const counted = /^(\d+) of (\d+)/.exec(track.standing);
    along =
      track.fraction ??
      (counted ? Number(counted[1]) / Math.max(1, Number(counted[2])) : undefined);
  }
  return along === undefined ? undefined : Math.min(1, Math.max(0, along));
}

/**
The one line under the figure: the day a countdown lands, what is asked
next, the streak, the last entry, or where it stands in words.
*/
export function glanceLine(goal: Goal, track: GoalTrack): string {
  if (goal.shape === 'date' && goal.dueOn) return weekdayShortDay(goal.dueOn);
  return (
    track.ask?.text ??
    (track.streak && track.streak.count > 0 ? track.streak.label : undefined) ??
    track.lastLabel ??
    track.standingInWords
  );
}

/**
A tile says a word only when the goal asks for a push, is behind or over,
or is paused.
*/
export function isAsking(track: GoalTrack): boolean {
  return (
    track.health === 'push' ||
    track.health === 'behind' ||
    track.health === 'over' ||
    track.healthLabel === 'Paused'
  );
}
