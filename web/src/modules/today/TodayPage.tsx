import { useState } from 'react';
import { ArrangeButton, Board, Screen, useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { samplePeople, SchemeToggle, WallHeader } from '@/shared/ds';

/**
What Today shows until a parent arranges it: the day down the left, then a
row for dinner and jobs, a row of people and the week across the bottom.
The tiles belong to other modules and are named here only by id.
*/
const defaults: readonly Placement[] = [
  { id: 'calendar.day', widget: 'calendar.day', size: '2x3' },
  { id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' },
  { id: 'meals.week', widget: 'meals.week', size: '1x1' },
  { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' },
  ...samplePeople.map((person): Placement => ({
    id: `me.person:${person.id}`,
    widget: 'me.person',
    size: '1x1',
    settings: { personId: person.id },
  })),
  { id: 'calendar.week', widget: 'calendar.week', size: '4x1' },
];

/**
The Today screen: a board that fills the wall without scrolling. Everything
on it is a widget from another module, so what Today shows is a matter of
arranging, not of code.
*/
export function TodayPage() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('today', { defaults });
  return (
    <Screen
      active="/today"
      header={
        <WallHeader
          time="10:05"
          date="Monday, December 14"
          pills={[]}
          aside={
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
