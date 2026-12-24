import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { DinnerSheet } from './DinnerSheet';
import { DINNER_SHEET, TONIGHT_TILE, WEEK_SHEET, WEEK_TILE } from './mealsBoard';
import {
  DinnerCardsPreview,
  GroceriesPreview,
  StockPreview,
  TonightPreview,
  WeekPreview,
} from './MealsPreviews';
import { DinnerCardsTile, GroceriesTile, StockTile } from './PageTiles';
import { TonightTile } from './TonightTile';
import { WeekSheet } from './WeekSheet';
import { WeekTile } from './WeekTile';

/**
What the server sends when nothing is planned.
*/
const nothingPlanned = { 'GET /meals/plan': () => ({ days: [] }) };

export const tonightWidget = defineWidget({
  id: TONIGHT_TILE,
  name: 'Dinner tonight',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  Component: TonightTile,
  Preview: TonightPreview,
  emptyState: nothingPlanned,
});

export const weekWidget = defineWidget({
  id: WEEK_TILE,
  name: 'Dinners this week',
  sizes: ['1x1', '1x2', '2x1'],
  parse: noSettings,
  Component: WeekTile,
  Preview: WeekPreview,
  emptyState: nothingPlanned,
});

export const dinnerCardsWidget = defineWidget({
  id: 'meals.days',
  name: "The week's dinners, as cards",
  sizes: ['6x1', '4x1', '4x2', '3x2'],
  parse: noSettings,
  Component: DinnerCardsTile,
  Preview: DinnerCardsPreview,
  emptyState: nothingPlanned,
});

export const groceriesWidget = defineWidget({
  id: 'meals.groceries',
  name: 'Grocery list',
  sizes: ['4x2', '3x2', '2x2', '2x3', '6x2'],
  parse: noSettings,
  Component: GroceriesTile,
  Preview: GroceriesPreview,
  emptyState: { 'GET /meals/groceries': () => ({ items: [] }) },
});

export const stockWidget = defineWidget({
  id: 'meals.stock',
  name: 'Meals in stock',
  sizes: ['2x2', '1x2', '2x1', '1x1'],
  parse: noSettings,
  Component: StockTile,
  Preview: StockPreview,
  emptyState: { 'GET /meals/stock': () => ({ items: [] }) },
});

export const dinnerSheet = defineSheet({ id: DINNER_SHEET, Component: DinnerSheet });

export const weekSheet = defineSheet({ id: WEEK_SHEET, Component: WeekSheet });
