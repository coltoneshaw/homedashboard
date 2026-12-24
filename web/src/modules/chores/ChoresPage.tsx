import { BoardPage, Page, useFamily } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from './api/useChoresBoard';

/**
How the Chores screen starts: a 2x1 of jobs for each person the server sends, and beside them the week, the star bank, the jobs nobody owns and what stars buy.
*/
function defaultsFor(personIds: readonly number[]): readonly Placement[] {
  return [
    { id: 'chores.race', widget: 'chores.race', size: '2x1' },
    ...personIds.map((personId): Placement => ({
      id: `chores.person:${personId}`,
      widget: 'chores.person',
      size: '2x1',
      settings: { personId },
    })),
    { id: 'chores.week', widget: 'chores.week', size: '2x1' },
    { id: 'chores.bank', widget: 'chores.bank', size: '1x1' },
    { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' },
    { id: 'chores.rewards', widget: 'chores.rewards', size: '2x2' },
    { id: 'chores.travel', widget: 'chores.travel', size: '1x1' },
  ];
}

/**
The Chores screen, a board: each person's jobs, the week, the star bank, the jobs nobody owns and what the stars can buy.
*/
export function ChoresPage() {
  const board = useChoresBoard();
  const { people: family } = useFamily();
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
  return (
    <BoardPage
      board="chores"
      defaults={defaultsFor(people.map((person) => person.personId))}
      title="Chores"
      detail="this week"
      people={family.flatMap((who) => {
        const person = people.find((candidate) => candidate.personId === who.id);
        return person
          ? { id: who.id, name: who.name, color: who.color, left: person.leftThisWeek }
          : [];
      })}
    />
  );
}
