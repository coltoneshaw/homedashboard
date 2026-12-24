import type { FitnessWeek } from '@/lib/wire';
import { BoardPage, Page } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useFitnessWeek } from './useFitnessWeek';
import { DONE_TILE, LOG_TILE, PEOPLE_TILE, WEEK_TILE } from './widgets';

/**
How the Fitness screen starts: a row for each parent sent, their score, their
week and what they did, so both parents fit on one page. A reader sent nobody starts with the one tile
that says there is more for the parents.
*/
function defaultsFor(week: FitnessWeek): readonly Placement[] {
  if (week.people.length === 0) return [{ id: PEOPLE_TILE, widget: PEOPLE_TILE, size: '2x1' }];
  const tile = (widget: string, size: Placement['size'], personId: number): Placement => ({
    id: `${widget}:${String(personId)}`,
    widget,
    size,
    settings: { personId },
  });
  const ids = week.people.map((person) => person.personId);
  return ids.flatMap((id) => [
    tile(DONE_TILE, '1x1', id),
    tile(WEEK_TILE, '3x1', id),
    tile(LOG_TILE, '2x1', id),
  ]);
}

/**
The Fitness screen, a board: each parent's score and week, and what they did.
*/
export function FitnessPage() {
  const week = useFitnessWeek();
  // Until the answer comes the page is only its frame, with the loading or the error in it.
  if (!week.data) {
    return (
      <Page title="Fitness" detail="this week">
        <QueryState query={week} errorTitle="Could not load the week">
          {() => null}
        </QueryState>
      </Page>
    );
  }
  return (
    <BoardPage
      board="fitness"
      defaults={defaultsFor(week.data)}
      title="Fitness"
      detail="this week"
    />
  );
}
