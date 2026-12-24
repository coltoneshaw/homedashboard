import { weekdayName } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { DinnerPicker } from '@/shared/ds';
import { minutesWords } from './planDays';
import { useClearDinner, usePlan, useRecipes, useSetDinner } from './usePlan';

/**
The picker for one day's dinner: our recipes, a name of its own, and taking
it off the plan. Closed while `date` is left out. It shows what the server
says if the change is refused, and closes when it goes through.
*/
export function PlanPicker({
  date,
  today,
  onClose,
}: {
  date: Day | undefined;
  today: Day;
  onClose: () => void;
}) {
  const recipes = useRecipes(date !== undefined);
  const plan = usePlan(date ?? today);
  const set = useSetDinner();
  const clear = useClearDinner();
  const day = plan.data?.find((candidate) => candidate.date === date);
  const done = { onSuccess: onClose };
  const failure = set.error;
  const close = () => {
    set.reset();
    clear.reset();
    onClose();
  };
  return (
    <DinnerPicker
      key={date ?? 'closed'}
      {...(date === undefined ? {} : { day: date === today ? 'tonight' : weekdayName(date) })}
      {...(recipes.data && {
        recipes: recipes.data.map((recipe) => {
          const note = minutesWords(recipe.prepMin + recipe.cookMin);
          return {
            id: recipe.id,
            title: recipe.title,
            ...(note && { note }),
            ...(recipe.photoUrl && { photo: recipe.photoUrl }),
          };
        }),
      })}
      {...(recipes.isError && { recipesError: recipes.error.message })}
      {...(day?.planned && day.title
        ? {
            current: day.title,
            onClear: async () => {
              if (date === undefined) return;
              await clear.mutateAsync(date);
              onClose();
            },
          }
        : {})}
      {...(failure ? { error: failure.message } : {})}
      isBusy={set.isPending || clear.isPending}
      onPickRecipe={(recipeId) => {
        if (date !== undefined) set.mutate({ date, dinner: { recipeId } }, done);
      }}
      onPickTitle={(title) => {
        if (date !== undefined) set.mutate({ date, dinner: { title } }, done);
      }}
      onClose={close}
    />
  );
}
