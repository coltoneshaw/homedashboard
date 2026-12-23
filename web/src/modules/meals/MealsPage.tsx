import { addDays, daySpan } from '@/lib/dates';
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
The Meals screen: the week's dinners from tonight as cards, then the grocery
list and the freezer. The dinners come from the server; the list and the
freezer are still sample until their endpoints exist.
*/
export function MealsPage() {
  const { today } = useNow();
  return (
    <BoardPage
      board="meals"
      defaults={defaults}
      title={`Meals · ${daySpan(today, addDays(today, 6))}`}
      actions={
        <>
          <Button kind="family">Plan next week</Button>
        </>
      }
    />
  );
}
