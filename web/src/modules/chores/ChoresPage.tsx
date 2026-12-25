import { Link } from 'react-router';
import { BoardPage, Page, useFamily, useRegistry, useSession } from '@/shared/board';
import { Button } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from './api/useChoresBoard';
import { defaultLayout } from './defaultLayout';

const TRAVEL = '/chores/travel';

/**
The way to Travel, there only when the server listed that page for this reader.
*/
function TravelLink() {
  const hasTravel = useRegistry().modules.some((module) =>
    module.routes?.some((route) => route.path === TRAVEL),
  );
  return hasTravel ? (
    <Button kind="quiet" component={Link} to={TRAVEL}>
      Travel
    </Button>
  ) : null;
}

/**
The Chores screen, a board: each person's jobs, the week, the star bank, the jobs nobody owns and what the stars can buy.
*/
export function ChoresPage() {
  const board = useChoresBoard();
  const { people: family } = useFamily();
  const session = useSession();
  // Until the answer comes the page is only its frame, with the loading or the error in it.
  if (!board.data) {
    return (
      <Page title="Chores" detail="this week">
        <QueryState query={board} errorTitle="Could not load the chores">
          {() => null}
        </QueryState>
      </Page>
    );
  }
  const { people } = board.data;
  const me = session.data?.personId;
  return (
    <BoardPage
      board="chores"
      defaults={defaultLayout(
        people.map((person) => ({
          personId: person.personId,
          jobs: person.jobs.length,
          isKid: family.find((who) => who.id === person.personId)?.isKid ?? false,
        })),
        me,
      )}
      title="Chores"
      detail="this week"
      actions={<TravelLink />}
      people={family.flatMap((who) => {
        const person = people.find((candidate) => candidate.personId === who.id);
        return person
          ? { id: who.id, name: who.name, color: who.color, left: person.leftThisWeek }
          : [];
      })}
    />
  );
}
