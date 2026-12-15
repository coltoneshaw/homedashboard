import { useNavigate } from 'react-router';
import { OffBoard } from '@/shared/board';
import { DinnerPicker, MealWeek } from '@/shared/ds';
import { sampleToday } from './mealsBoard';
import { dinnerOptions, sampleMeals } from './mealsFixtures';
import { useDinnerPlan } from './useDinnerPlan';

/**
"Tue 15" on a meal card is "Tue" in the week list.
*/
const weekday = (day: string) => day.split(' ', 1)[0] ?? day;

/**
The dinners for the rest of the week on a board. A day with none can be
planned from here; the tile opens the Meals screen.
*/
export function WeekTile() {
  const plan = useDinnerPlan();
  const navigate = useNavigate();
  const days = sampleMeals
    .filter((slot) => slot.date !== sampleToday)
    .map((slot) => {
      const picked = plan.planned[slot.date];
      return {
        date: slot.date,
        weekday: weekday(slot.day),
        ...('meal' in slot && { dinner: { title: slot.meal.title } }),
        ...(!('meal' in slot) && picked && { dinner: { title: picked.title }, canChange: true }),
      };
    });
  const planning = sampleMeals.find((slot) => slot.date === plan.planning);
  return (
    <>
      <MealWeek
        days={days}
        onPlanDay={plan.open}
        onOpen={() => {
          void navigate('/meals');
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
