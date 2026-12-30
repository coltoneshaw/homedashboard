import { defineSheet, defineWidget, fieldSettings, noSettings, tileRead } from '@/shared/board';
import { dayOr } from '@/lib/dates';
import { groceriesQuery } from './useGroceries';
import { comingQuery, planQuery } from './usePlan';
import { stockQuery } from './useStock';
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
import { type TonightSettings, TonightTile } from './TonightTile';
import { WeekSheet } from './WeekSheet';
import { WeekTile } from './WeekTile';

/**
What the server sends when nothing is planned.
*/
const nothingPlanned = { 'GET /meals/plan': () => ({ days: [] }) };

export const tonightWidget = defineWidget({
  id: TONIGHT_TILE,
  name: 'Dinner tonight',
  sizes: ['2x1', '1x1', '1x2', '2x2'],
  ...fieldSettings<TonightSettings>({
    defaults: { day: '' },
    fields: [{ kind: 'date', key: 'day', label: 'The day', description: 'Left empty, tonight.' }],
  }),
  reads: (settings, now) => [tileRead(planQuery(dayOr(settings.day, now.today)))],
  Component: TonightTile,
  Preview: TonightPreview,
  emptyState: nothingPlanned,
});

export const weekWidget = defineWidget({
  id: WEEK_TILE,
  name: 'Next dinners',
  sizes: ['1x1', '1x2', '2x1'],
  parse: noSettings,
  reads: (_settings, now) => [tileRead(comingQuery(now.today))],
  Component: WeekTile,
  Preview: WeekPreview,
  emptyState: nothingPlanned,
});

export const dinnerCardsWidget = defineWidget({
  id: 'meals.days',
  name: "The week's dinners, as cards",
  sizes: ['6x1', '4x1', '4x2', '3x2'],
  parse: noSettings,
  reads: (_settings, now) => [tileRead(planQuery(now.today))],
  Component: DinnerCardsTile,
  Preview: DinnerCardsPreview,
  emptyState: nothingPlanned,
});

export const groceriesWidget = defineWidget({
  id: 'meals.groceries',
  name: 'Grocery list',
  sizes: ['4x2', '4x1', '3x2', '2x2', '2x3', '6x2'],
  parse: noSettings,
  reads: () => [tileRead(groceriesQuery())],
  Component: GroceriesTile,
  Preview: GroceriesPreview,
  emptyState: { 'GET /lists': () => ({ lists: [] }) },
});

export const stockWidget = defineWidget({
  id: 'meals.stock',
  name: 'Meals in stock',
  sizes: ['2x2', '1x2', '2x1', '1x1'],
  parse: noSettings,
  reads: () => [tileRead(stockQuery())],
  Component: StockTile,
  Preview: StockPreview,
  emptyState: { 'GET /meals/stock': () => ({ items: [] }) },
});

export const dinnerSheet = defineSheet({ id: DINNER_SHEET, Component: DinnerSheet });

export const weekSheet = defineSheet({ id: WEEK_SHEET, Component: WeekSheet });
