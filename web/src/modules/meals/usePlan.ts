import { queryOptions, useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { addDays, weekOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';

const keys = keysFor('meals');

/**
The household's week, Monday to Sunday, that holds `today`: one entry for every
day, planned or not. Every Meals screen reads this one answer.
*/
export function usePlan(today: Day) {
  return useQuery({ ...planQuery(today), select: (plan) => plan.days });
}

/**
The read of the week that holds `today`: what `usePlan` runs and what a board
fetches before it is opened.
*/
export function planQuery(today: Day) {
  const days = weekOf(today);
  const query = { from: days[0] ?? today, to: days[6] ?? today };
  return queryOptions({
    queryKey: keys.sub('plan', query),
    queryFn: () => api('GET /meals/plan', { query }),
  });
}

/**
The next seven dinners from `today`, tonight first, running into next week:
one entry for every day, planned or not.
*/
export function useComingPlan(today: Day) {
  return useQuery({ ...comingQuery(today), select: (plan) => plan.days });
}

/**
The read of the seven days from `today`: what `useComingPlan` runs and what a
board fetches before it is opened.
*/
export function comingQuery(today: Day) {
  const query = { from: today, to: addDays(today, 6) };
  return queryOptions({
    queryKey: keys.sub('plan', query),
    queryFn: () => api('GET /meals/plan', { query }),
  });
}

/**
The family's recipes, for the picker. Read only while the picker is open.
*/
export function useRecipes(isWanted: boolean) {
  return useQuery({
    queryKey: keys.sub('recipes'),
    queryFn: () => api('GET /meals/recipes'),
    select: (list) => list.recipes,
    enabled: isWanted,
  });
}

/**
Sets a day's dinner: a recipe, or a name of its own. The server says who may.
*/
export function useSetDinner() {
  return useChange(
    'PUT /meals/plan/{date}',
    (given: { date: Day; dinner: { recipeId: number } | { title: string } }) => ({
      path: { date: given.date },
      body: given.dinner,
    }),
  );
}

/**
Keeps the servings a day is cooked for. Parents only: the server says so, and a
bare wall gets the platform's PIN pad.
*/
export function useSetServings() {
  return useChange('PUT /meals/plan/{date}/servings', (given: { date: Day; servings: number }) => ({
    path: { date: given.date },
    body: { servings: given.servings },
  }));
}

/**
Copies the dinners of one week onto another, both given by their Monday. Parents
only: the server says so, and a bare wall gets the platform's PIN pad. Days
already planned are kept.
*/
export function useCopyWeek() {
  return useChange('POST /meals/plan/copy', (given: { fromMonday: Day; toMonday: Day }) => ({
    body: given,
  }));
}

/**
Takes a day's dinner off the plan.
*/
export function useClearDinner() {
  return useChange('DELETE /meals/plan/{date}', (date: Day) => ({ path: { date } }));
}
