import { clockWords } from '@/shared/ds';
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
A prep step's words: "Start by 9:00 AM".
*/
export function prepWords(step: { note: string; atTime?: string }): string {
  return step.atTime ? `${step.note} by ${clockWords(step.atTime)}` : step.note;
}

/**
The prep steps of a dinner, each with whether it is ticked off.
*/
export function prepFor(date: string, meal: object, have: Have) {
  const steps: readonly { note: string; atTime?: string }[] =
    'prep' in meal ? (meal.prep as never) : [];
  return steps.map((step) => ({ ...step, isDone: have[`ahead-${date}`] ?? false }));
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
    prep: prepFor(slot.date, meal, have),
    ...('prep' in meal && {
      ahead: {
        note: meal.prep.map((step) => prepWords(step)).join(', '),
        isDone: have[`ahead-${slot.date}`] ?? false,
      },
    }),
    ...('serveTime' in meal && { serveTime: meal.serveTime }),
    ...(toBuyFor(today, slot.date, have) && { toBuy: toBuyFor(today, slot.date, have) }),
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
