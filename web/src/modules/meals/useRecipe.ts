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
  });
}
