import type { FitnessStrength, FitnessWeek } from '@/lib/wire';
import type { Placement } from '@/shared/board';
import {
  DONE_TILE,
  LIFT_TILE,
  LIFTS_TILE,
  LOG_TILE,
  NEXT_TILE,
  PEOPLE_TILE,
  WEEK_TILE,
} from './widgets';

// Beside a person's Next, four tiles a half row each: lifts, then the log.
const LIFTS_SHOWN = 3;
const BESIDE = 4;

/**
How the Fitness screen starts: for each parent sent, the next session first
and largest, then One lift for each of their lifts lifted most lately (up to
three), then the log, with Week, Done and the Lifts bars, in that order, in the
places a lift would take. Every
tile beside Next is a half row (2x1), so a parent's tiles fill whole rows at
six columns (two rows) and at four (three). A reader sent nobody starts with
the people tile at its wide size (6x2), which fills the row at every width and
says whose screen this is.
*/
export function startBoard(
  week: FitnessWeek,
  lifts: readonly FitnessStrength[],
): readonly Placement[] {
  if (week.people.length === 0) return [{ id: PEOPLE_TILE, widget: PEOPLE_TILE, size: '6x2' }];
  const tile = (widget: string, size: Placement['size'], personId: number): Placement => ({
    id: `${widget}:${String(personId)}`,
    widget,
    size,
    settings: { personId },
  });
  return week.people.flatMap(({ personId }) => {
    const theirs = lifts
      .filter((lift) => lift.personId === personId)
      .toSorted((a, b) => b.lastDay.localeCompare(a.lastDay))
      .slice(0, LIFTS_SHOWN)
      .map((lift): Placement => ({
        id: `${LIFT_TILE}:${String(personId)}:${lift.lift}`,
        widget: LIFT_TILE,
        size: '2x1',
        settings: { personId, lift: lift.lift },
      }));
    const fillers = [
      tile(WEEK_TILE, '2x1', personId),
      tile(DONE_TILE, '2x1', personId),
      tile(LIFTS_TILE, '2x1', personId),
    ];
    return [
      tile(NEXT_TILE, '2x2', personId),
      ...theirs,
      ...fillers.slice(0, Math.max(0, BESIDE - 1 - theirs.length)),
      tile(LOG_TILE, '2x1', personId),
    ];
  });
}
