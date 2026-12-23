import { addDays } from '@/lib/dates';
import type { MealPlanDay } from '@/lib/wire';
import { mealPlan, mealPlanDay, mealToBuy, mealUnplannedDay } from '@/test/wireFixtures';

type Given = Omit<MealPlanDay, 'date'>;

/**
A day with a recipe, Jo cooking it at 6:30 PM, with what the test changes.
*/
export function recipeDay(overrides: Partial<Given> = {}): Given {
  const { date: _date, ...rest } = mealPlanDay(overrides);
  return rest;
}

/**
A day with only a title: no recipe, cook, time or minutes.
*/
export function freeDay(title: string): Given {
  return { planned: true, title, toBuy: mealToBuy(), prep: [] };
}

/**
A server for the plan: for the days a screen asks for it answers what the
test put at that many days from the first, and "not planned" for the rest.
*/
export function planStub(planned: Readonly<Record<number, Given>>) {
  return ({ query }: { query: URLSearchParams }) => {
    const from = query.get('from') ?? '';
    const to = query.get('to') ?? '';
    const days: MealPlanDay[] = [];
    for (let offset = 0, date = from; date <= to; offset += 1, date = addDays(from, offset)) {
      const given = planned[offset];
      days.push(given ? { ...given, date } : mealUnplannedDay(date));
    }
    return mealPlan({ days });
  };
}
