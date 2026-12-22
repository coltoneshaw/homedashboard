import { defineWidget, noSettings } from '@/shared/board';
import { ActivityTile } from '../lists/ActivityTile';
import { ActivityPreview } from '../lists/listPreviews';
import { noEntries, noGoals } from './emptyGoals';

export const activityWidget = defineWidget({
  id: 'goals.activity',
  name: 'Lately',
  sizes: ['1x1', '2x1', '2x2'],
  parse: noSettings,
  emptyState: { ...noGoals, ...noEntries },
  Preview: ActivityPreview,
  Component: ActivityTile,
});
