import { Button } from '@mantine/core';
import { useState } from 'react';
import { ArrangeButton, Board, Screen, useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { PageBar, SchemeToggle } from '@/shared/ds';

/**
How the Meals screen starts: the week's dinners across the top, then the
grocery list with what is ready to heat beside it.
*/
const defaults: readonly Placement[] = [
  { id: 'meals.days', widget: 'meals.days', size: '6x1' },
  { id: 'meals.groceries', widget: 'meals.groceries', size: '4x2' },
  { id: 'meals.stock', widget: 'meals.stock', size: '2x2' },
];

/**
The Meals screen, a board drafted on sample data: the week's dinners as
cards that open full screen with the recipe and what each needs, then the
grocery list and the freezer. Ticks last while the app is open until the
Meals endpoints exist.
*/
export function MealsPage() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('meals', { defaults });
  return (
    <Screen
      active="/meals"
      header={
        <PageBar
          title="Meals · December 14 to 20"
          actions={
            <>
              <Button color="sun">Plan next week</Button>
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
