import { defineWidget, noSettings } from '@/shared/board';
import { YEAR_TILE } from '../goalsBoard';
import { YearTile } from '../YearTile';

export const yearWidget = defineWidget({
  id: YEAR_TILE,
  name: 'Our word for the year',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  Component: YearTile,
});
