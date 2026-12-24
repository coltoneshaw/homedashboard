import { useState } from 'react';
import { useFamily, useNow } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { MealSheet } from '@/shared/ds';
import { AddNeeded } from './AddNeeded';
import { ingredientRow } from './ingredientWords';
import { dinnerOf, minutesWords, whenWords } from './planDays';
import { usePlan } from './usePlan';
import { useRecipe } from './useRecipe';

/**
One day's dinner, full screen. Its subject is the date. It shows what the day
has, and for a day with a recipe the recipe too: what it needs, the steps and
how many it is cooked for. A day with only a name has none of those, and never
another dinner's. A closed sheet is unmounted, so the step it was on and the
servings asked are lost on close: right for a sheet used while cooking.
*/
export function DinnerSheet({ subject, onClose }: SheetProperties) {
  const { today } = useNow();
  const { people } = useFamily();
  const plan = usePlan(today);
  const day = plan.data?.find((candidate) => candidate.date === subject);
  // Asked for; left alone, the recipe's own number.
  const [isAdding, setAdding] = useState(false);
  const [asked, setAsked] = useState<{ date: string | undefined; servings: number }>();
  const own = asked && asked.date === subject ? asked.servings : undefined;
  const recipe = useRecipe(day?.recipeId, own ?? day?.servings);
  const dinner = day?.planned ? dinnerOf(day, people) : undefined;
  const minutes = minutesWords(day?.totalMin);
  const full = recipe.data;
  const photo = full?.photoFullUrl ?? full?.photoUrl ?? dinner?.photo;
  const names = new Map(full?.ingredients.map((item) => [item.id, ingredientRow(item).lead]));
  return (
    <>
      <MealSheet
        {...(day && dinner
          ? {
              meal: {
                title: dinner.title,
                when: whenWords(day.date, today),
                ...(photo && { photo }),
                ...(dinner.cook && { cook: dinner.cook }),
                facts: minutes ? [minutes] : [],
                ...(full?.servings !== undefined && {
                  servings: {
                    value: own ?? full.servings,
                    onChange: (servings: number) => {
                      setAsked({ date: subject, servings });
                    },
                  },
                }),
                ...(full?.editUrl && { editUrl: full.editUrl }),
                ...(day.recipeId !== undefined &&
                  recipe.isPending && { recipeState: 'loading' as const }),
                ...(recipe.isError && { recipeState: 'failed' as const }),
                ahead: dinner.prep.map((step) => ({ note: step.note, isDone: step.isDone })),
                ingredients: full ? full.ingredients.map((item) => ingredientRow(item)) : [],
                ...(full &&
                  full.ingredients.length > 0 && {
                    onAddNeeded: () => {
                      setAdding(true);
                    },
                  }),
                steps: full
                  ? full.steps.map((step) => ({
                      id: String(step.id),
                      text: step.text,
                      uses: step.uses.map((id) => names.get(id) ?? '').filter(Boolean),
                    }))
                  : [],
              },
            }
          : {})}
        onClose={onClose}
      />
      {full && day?.recipeId !== undefined ? (
        <AddNeeded
          opened={isAdding}
          onClose={() => {
            setAdding(false);
          }}
          recipeId={day.recipeId}
          date={day.date}
          shownServings={full.servings}
        />
      ) : null}
    </>
  );
}
