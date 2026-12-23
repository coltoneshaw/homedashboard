import { useFamily, useNow } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { MealSheet } from '@/shared/ds';
import { dinnerOf, minutesWords, whenWords } from './planDays';
import { usePlan } from './usePlan';

/**
One day's dinner, full screen. Its subject is the date. It shows what the day
has: the name, who cooks, the time and the minutes. Ingredients and steps
come with the recipe read; until then there are none, never another dinner's.
*/
export function DinnerSheet({ subject, onClose }: SheetProperties) {
  const { today } = useNow();
  const { people } = useFamily();
  const plan = usePlan(today);
  const day = plan.data?.find((candidate) => candidate.date === subject);
  const dinner = day?.planned ? dinnerOf(day, people) : undefined;
  const minutes = minutesWords(day?.totalMin);
  return (
    <MealSheet
      {...(day && dinner
        ? {
            meal: {
              title: dinner.title,
              when: whenWords(day.date, today),
              ...(dinner.cook && { cook: dinner.cook }),
              facts: [
                ...(minutes ? [minutes] : []),
                ...(day.servings ? [`Serves ${String(day.servings)}`] : []),
              ],
              ingredients: [],
              steps: [],
            },
          }
        : {})}
      onClose={onClose}
      onHave={() => undefined}
    />
  );
}
