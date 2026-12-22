import {
  mealWeekFor,
  recipesFor,
  sampleListed,
  sampleRecipes,
  sampleStaples,
} from './mealsFixtures';

type Have = Readonly<Record<string, boolean>>;

/**
How many of a dinner's ingredients are not in the house.
*/
export function toBuyCount(today: string, date: string, have: Have): number {
  const recipe = recipesFor(today)[date];
  return recipe ? recipe.ingredients.filter((item) => have[item.id] !== true).length : 0;
}

/**
Puts together everything the full-screen meal view shows for one date, from
the sample data. Gives nothing for a date with no dinner planned.
*/
export function sheetMeal(today: string, date: string | undefined, have: Have) {
  const slot = mealWeekFor(today).find((candidate) => candidate.date === date);
  const recipe = date === undefined ? undefined : recipesFor(today)[date];
  if (!slot || !recipe || !('meal' in slot)) return;
  const { meal } = slot;
  return {
    title: meal.title,
    when: recipe.when,
    facts: 'facts' in meal ? meal.facts : [meal.note],
    ingredients: recipe.ingredients.map((item) => ({ ...item, isHave: have[item.id] ?? false })),
    steps: recipe.steps,
    ...('photo' in meal && { photo: meal.photo }),
    ...('sides' in meal && { sides: meal.sides }),
    ...('cook' in meal && { cook: meal.cook }),
    ...('ahead' in meal && {
      ahead: { note: meal.ahead, isDone: have[`ahead-${slot.date}`] ?? false },
    }),
  };
}

/**
The grocery list: every dinner ingredient that was listed when the week was
planned or has since been marked as not in the house, then the staples.
*/
export function groceryItems(have: Have) {
  const forDinners = sampleRecipes.flatMap((recipe) =>
    recipe.ingredients
      .filter((item) => sampleListed.has(item.id) || have[item.id] !== true)
      .map((item) => ({
        ...item,
        detail: [item.amount, `for ${recipe.when === 'Tonight' ? 'tonight' : recipe.when}`]
          .filter(Boolean)
          .join(', '),
        isGot: have[item.id] ?? false,
      })),
  );
  return [
    ...forDinners,
    ...sampleStaples.map((item) => ({ ...item, isGot: have[item.id] ?? false })),
  ];
}
