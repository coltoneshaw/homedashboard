import { prepWords } from '@/shared/ds';
import { createSampleStore } from '@/lib/sampleStore';
import { sampleMeals } from './mealsFixtures';

/**
A dinner the family makes.
*/
export interface RecipeRow {
  id: string;
  title: string;
  personId: string;
  time: string;
  ahead: string;
}

const recipes = createSampleStore<readonly RecipeRow[]>(
  sampleMeals.flatMap((day, index) => {
    if (!('meal' in day) || !('photo' in day.meal)) return [];
    return {
      id: `m-${index}`,
      title: day.meal.title,
      personId: 'cook' in day.meal ? String(day.meal.cook.id) : '',
      time: day.meal.note,
      ahead: 'prep' in day.meal ? day.meal.prep.map((step) => prepWords(step)).join(', ') : '',
    };
  }),
);

/**
The dinners the family makes as Admin edits them, until the Recipes endpoints exist.
*/
export function useRecipeRows() {
  return [recipes.useValue(), recipes.set] as const;
}
