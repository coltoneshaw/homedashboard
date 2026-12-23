import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';

const keys = keysFor('meals');

/**
One recipe in full, scaled to `servings` (the recipe's own when left out). Read
only for a day that has a recipe.
*/
export function useRecipe(recipeId: number | undefined, servings: number | undefined) {
  return useQuery({
    queryKey: keys.sub('recipe', { id: String(recipeId ?? ''), servings: String(servings ?? '') }),
    queryFn: () =>
      api('GET /meals/recipes/{id}', {
        path: { id: recipeId ?? 0 },
        ...(servings !== undefined && { query: { servings } }),
      }),
    enabled: recipeId !== undefined,
    // A new servings number keeps the last answer on screen while it loads: only of the same recipe.
    placeholderData: (previous, previousQuery) =>
      isOfRecipe(previousQuery?.queryKey, recipeId) ? previous : undefined,
  });
}

function isOfRecipe(key: readonly unknown[] | undefined, recipeId: number | undefined) {
  const part = key?.[2];
  return (
    typeof part === 'object' && part !== null && 'id' in part && part.id === String(recipeId ?? '')
  );
}
