import { OffBoard, useNow, useOpenSheet } from '@/shared/board';
import { DinnerPicker, MealWeek } from '@/shared/ds';
import { WEEK_SHEET } from './mealsBoard';
import { dinnerOptions, mealDaysFrom } from './mealsFixtures';
import { useDinnerPlan } from './useDinnerPlan';

/**
"Tue 15" on a meal card is "Tue" in the week list.
*/
const weekday = (day: string) => day.split(' ', 1)[0] ?? day;

/**
Seven dinners from tonight on a board, tonight first. A day with none can be
planned from here; the tile and its "+N more" open the whole week in a sheet.
*/
export function WeekTile() {
  const plan = useDinnerPlan();
  const { open } = useOpenSheet();
  const { today } = useNow();
  const week = mealDaysFrom(today);
  const days = week.map((slot) => {
    const picked = plan.planned[slot.date];
    return {
      date: slot.date,
      weekday: slot.isToday ? 'Tonight' : weekday(slot.day),
      isToday: slot.isToday,
      ...('meal' in slot && { dinner: { title: slot.meal.title } }),
      ...(!('meal' in slot) && picked && { dinner: { title: picked.title }, canChange: true }),
    };
  });
  const planning = week.find((slot) => slot.date === plan.planning);
  return (
    <>
      <MealWeek
        days={days}
        onPlanDay={plan.open}
        onOpen={() => {
          open(WEEK_SHEET, today);
        }}
      />
      <OffBoard>
        <DinnerPicker
          {...(planning ? { day: weekday(planning.day) } : {})}
          options={dinnerOptions}
          stock={plan.stock}
          onAddStock={plan.addStock}
          {...(plan.current === undefined ? {} : { current: plan.current, onClear: plan.clear })}
          onPick={plan.pick}
          onClose={plan.close}
        />
      </OffBoard>
    </>
  );
}
