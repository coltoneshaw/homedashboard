import { daySpan, weekOf } from '@/lib/dates';
import { BoardPage, useNow } from '@/shared/board';
import { Button } from '@/shared/ds';
import { mealsBoard } from './mealsBoard';

/**
The Meals screen: the week's dinners, Monday to Sunday, as cards, then the grocery
list and the freezer. The dinners come from the server; the list and the
freezer are still sample until their endpoints exist.
*/
export function MealsPage() {
  const week = weekOf(useNow().today);
  return (
    <BoardPage
      board={mealsBoard.key}
      defaults={mealsBoard.defaults}
      title="Meals"
      detail={daySpan(week[0] ?? '', week[6] ?? '')}
      actions={
        <>
          <Button kind="family">Plan next week</Button>
        </>
      }
    />
  );
}
