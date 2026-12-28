import type { Placement } from '@/shared/board';

/**
The ids the meals module's tiles and sheet go by.
*/
export const TONIGHT_TILE = 'meals.tonight';
export const WEEK_TILE = 'meals.week';
export const DINNER_SHEET = 'meals.dinner';
export const WEEK_SHEET = 'meals.dinners';

/**
How the Meals screen starts: the week's dinners across the top in one low
row, then the grocery list two rows tall with what is ready to heat beside
it, so the cook has the week and the list together.
*/
const defaults: readonly Placement[] = [
  { id: 'meals.days', widget: 'meals.days', size: '6x1' },
  { id: 'meals.groceries', widget: 'meals.groceries', size: '4x2' },
  { id: 'meals.stock', widget: 'meals.stock', size: '2x2' },
];

/**
The Meals page's board: what the page draws, and what the platform fetches
before it is opened.
*/
export const mealsBoard = { key: 'meals', defaults };
