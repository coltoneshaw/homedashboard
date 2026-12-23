import { sampleListed, sampleRecipes, sampleStaples } from './mealsFixtures';

type Have = Readonly<Record<string, boolean>>;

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
