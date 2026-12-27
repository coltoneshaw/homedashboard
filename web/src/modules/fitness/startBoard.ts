import type { FitnessStrength, FitnessWeek } from '@/lib/wire';
import type { Placement } from '@/shared/board';
import {
  DONE_TILE,
  LIFT_TILE,
  LOG_TILE,
  NEXT_TILE,
  PEOPLE_TILE,
  WEEK_TILE,
} from './widgets';

// Beside Next and the log (2x2 each), a column of two half rows.
const BESIDE = 2;

/**
How the Fitness screen starts: for each parent sent, the next session and the
log, each 2x2, then a column of two half rows (2x1): One lift for the two
lifts they lifted most lately, or Week and Done, in that order, in the places a
lift would take. That is two whole rows a parent at six
columns and three at four, so two parents fill the wall's one page with no
hole. Nothing goes after them: one row more and the wall would page two rows
at a time. A reader sent nobody starts with the people tile at its wide size
(6x2), which fills the row at every width and says whose screen this is.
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
  const blocks = week.people.map(({ personId }) => {
    const halves = [
      ...lifts
        .filter((lift) => lift.personId === personId)
        .toSorted((a, b) => b.lastDay.localeCompare(a.lastDay))
        .slice(0, BESIDE)
        .map(
          (lift): Placement => ({
            id: `${LIFT_TILE}:${String(personId)}:${lift.lift}`,
            widget: LIFT_TILE,
            size: '2x1',
            settings: { personId, lift: lift.lift },
          }),
        ),
      tile(WEEK_TILE, '2x1', personId),
      tile(DONE_TILE, '2x1', personId),
    ];
    return [
      tile(NEXT_TILE, '2x2', personId),
      tile(LOG_TILE, '2x2', personId),
      ...halves.slice(0, BESIDE),
    ];
  });
  return blocks.flat();
}
