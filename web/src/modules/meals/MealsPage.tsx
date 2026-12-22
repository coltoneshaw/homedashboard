import { daySpan, weekOf } from '@/lib/dates';
import { BoardPage, useNow } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { Button } from '@/shared/ds';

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
  const week = weekOf(useNow().today);
  return (
    <BoardPage
      board="meals"
      defaults={defaults}
      isSample
      title={`Meals · ${daySpan(week[0] ?? '', week[6] ?? '')}`}
      actions={
        <>
          <Button kind="family">Plan next week</Button>
        </>
      }
    />
  );
}
