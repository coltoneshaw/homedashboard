import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { DinnerSheet } from './DinnerSheet';
import { DINNER_SHEET, TONIGHT_TILE, WEEK_TILE } from './mealsBoard';
import { TonightTile } from './TonightTile';
import { WeekTile } from './WeekTile';

export const tonightWidget = defineWidget({
  id: TONIGHT_TILE,
  name: 'Dinner tonight',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  Component: TonightTile,
});

export const weekWidget = defineWidget({
  id: WEEK_TILE,
  name: 'Dinners this week',
  sizes: ['1x1', '1x2', '2x1'],
  parse: noSettings,
  Component: WeekTile,
});

export const dinnerSheet = defineSheet({ id: DINNER_SHEET, Component: DinnerSheet });
