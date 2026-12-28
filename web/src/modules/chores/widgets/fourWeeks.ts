import { defineWidget, noSettings } from '@/shared/board';
import { FourWeeksPreview, FourWeeksTile } from './FourWeeksTile';
import { noChores } from './noChores';

export const fourWeeksWidget = defineWidget({
  id: 'chores.fourWeeks',
  name: 'Last four weeks',
  sizes: ['2x1'],
  parse: noSettings,
  emptyState: noChores,
  Component: FourWeeksTile,
  Preview: FourWeeksPreview,
});
