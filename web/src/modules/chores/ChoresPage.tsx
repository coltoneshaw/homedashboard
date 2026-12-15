import { useState } from 'react';
import { ArrangeButton, Board, Screen, useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { PageBar, SchemeToggle } from '@/shared/ds';
import { sampleChores } from './choresFixtures';
import { useChores } from './choresStore';

/**
How the Chores screen starts: a tall column of jobs for each person, and
beside them the star bank and the jobs nobody owns over what stars buy.
*/
const defaults: readonly Placement[] = [
  ...sampleChores.map((person): Placement => ({
    id: `chores.person:${person.id}`,
    widget: 'chores.person',
    size: '1x3',
    settings: { personId: person.id },
  })),
  { id: 'chores.bank', widget: 'chores.bank', size: '1x1' },
  { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' },
  { id: 'chores.rewards', widget: 'chores.rewards', size: '2x2' },
];

/**
The Chores screen, a board drafted on sample data: a column of jobs per
person, the jobs nobody owns, the family's star bank and what the stars can
buy. Every job ticked lights a star in that person's colour. Ticks and
spending last only while the app is open until the Chores endpoints exist.
*/
export function ChoresPage() {
  const { people: columns } = useChores();
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('chores', { defaults });
  const people = columns.map((person) => ({
    id: person.id,
    name: person.name,
    color: person.color,
    left: [...person.weekly, ...person.monthly].filter((chore) => !chore.isDone).length,
  }));
  return (
    <Screen
      active="/chores"
      people={people}
      header={
        <PageBar
          title="Chores · this week"
          actions={
            <>
              <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
              <SchemeToggle />
            </>
          }
        />
      }
    >
      <Board
        layout={layout}
        isArranging={isArranging}
        rows="fit"
        columns={{ base: 1, sm: 2, lg: 6 }}
      />
    </Screen>
  );
}
