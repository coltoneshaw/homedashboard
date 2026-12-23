import { useNow, useOpenSheet } from '@/shared/board';
import { MealWeek } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { WEEK_SHEET } from './mealsBoard';
import { dayWords } from './planDays';
import { usePlan } from './usePlan';

/**
The week's dinners, Monday to Sunday, on a board, tonight marked. The tile and its
"+N more" open the whole week in a sheet.
*/
export function WeekTile() {
  const { open } = useOpenSheet();
  const { today } = useNow();
  const plan = usePlan(today);
  return (
    <QueryState query={plan} errorTitle="Could not load the week's dinners">
      {(days) => (
        <MealWeek
          days={days.map((day) => ({
            date: day.date,
            weekday: dayWords(day.date, today),
            isToday: day.date === today,
            ...(day.planned && { dinner: { title: day.title ?? '' } }),
          }))}
          onOpen={() => {
            open(WEEK_SHEET, today);
          }}
        />
      )}
    </QueryState>
  );
}
