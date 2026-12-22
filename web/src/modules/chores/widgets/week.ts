import { defineWidget, noSettings } from '@/shared/board';
import { noChores } from './noChores';
import { WeekPreview } from './WeekPreview';
import { WeekTile } from './WeekTile';

export const weekWidget = defineWidget({
  id: 'chores.week',
  name: 'Jobs this week',
  sizes: ['2x2', '2x1', '1x1'],
  parse: noSettings,
  emptyState: noChores,
  Preview: WeekPreview,
  Component: WeekTile,
});
