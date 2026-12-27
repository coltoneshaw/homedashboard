import { defineWidget, noSettings } from '@/shared/board';
import { YEAR_TILE } from '../goalsBoard';
import { YearPreview, YearTile } from '../YearTile';
import { noGoals } from './emptyGoals';

export const yearWidget = defineWidget({
  id: YEAR_TILE,
  name: 'Our word for the year',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  emptyState: {
    ...noGoals,
    'GET /goal-containers': () => ({ containers: [], isMoreForParents: false }),
  },
  Preview: YearPreview,
  Component: YearTile,
});
