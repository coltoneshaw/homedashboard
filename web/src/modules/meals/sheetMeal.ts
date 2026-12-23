import { prepWords } from '@/shared/ds';
import {
  mealWeekFor,
  recipesFor,
  sampleListed,
  sampleRecipes,
  sampleStaples,
} from './mealsFixtures';

type Have = Readonly<Record<string, boolean>>;

/**
What still has to be bought for a dinner, as the marks row shows it: how many,
and the name when it is one thing. Nothing when everything is in the house.
*/
export function toBuyFor(today: string, date: string, have: Have) {
  const missing = (recipesFor(today)[date]?.ingredients ?? []).filter(
    (item) => have[item.id] !== true,
  );
  const [first] = missing;
  if (!first) return;
  return {
    count: missing.length,
    ...(missing.length === 1 && { firstName: first.name.toLowerCase() }),
  };
}

/**
Whether a dinner's prep step is ticked off. Each step has its own mark.
*/
export function prepKey(date: string, index: number): string {
  return `ahead-${date}-${index}`;
}

/**
The prep steps of a dinner, each with whether it is ticked off.
*/
export function prepFor(
  date: string,
  steps: readonly { note: string; atTime?: string }[] | undefined,
  have: Have,
) {
  return (steps ?? []).map((step, index) => ({
    ...step,
    isDone: have[prepKey(date, index)] ?? false,
  }));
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
  const prep = prepFor(slot.date, 'prep' in meal ? meal.prep : undefined, have);
  const toBuy = toBuyFor(today, slot.date, have);
  return {
    title: meal.title,
    when: recipe.when,
    facts: 'facts' in meal ? meal.facts : [meal.note],
    ingredients: recipe.ingredients.map((item) => ({ ...item, isHave: have[item.id] ?? false })),
    steps: recipe.steps,
    ...('photo' in meal && { photo: meal.photo }),
    ...('sides' in meal && { sides: meal.sides }),
    ...('cook' in meal && { cook: meal.cook }),
    prep,
    ...(prep[0] && {
      ahead: { note: prepWords(prep[0]), isDone: prep[0].isDone },
    }),
    ...('serveTime' in meal && { serveTime: meal.serveTime }),
    ...(toBuy && { toBuy }),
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
