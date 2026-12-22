import { defineWidget, noSettings } from '@/shared/board';
import { WeekTile } from './WeekTile';

export const weekWidget = defineWidget({
  id: 'chores.week',
  name: 'Jobs this week',
  sizes: ['2x2', '2x1', '1x1'],
  parse: noSettings,
  Component: WeekTile,
});
