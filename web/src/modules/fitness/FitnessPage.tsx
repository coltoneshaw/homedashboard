import { BoardPage, Page } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { startBoard } from './startBoard';
import { useFitnessWeek } from './useFitnessWeek';
import { useStrength } from './useStrength';

/**
The Fitness screen, a board: each parent's next session, their lifts and what they did.
*/
export function FitnessPage() {
  const week = useFitnessWeek();
  const strength = useStrength();
  // Until the answers come the page is only its frame, with the loading or the
  // error in it. The lifts only choose tiles: without them the board starts
  // with Week, Done and the Lifts bars in their places.
  if (!week.data || strength.isPending) {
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
      defaults={startBoard(week.data, strength.data?.lifts ?? [])}
      title="Fitness"
      detail="this week"
    />
  );
}
