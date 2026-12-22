import { defineWidget, noSettings } from '@/shared/board';
import { DueTile } from '../lists/DueTile';
import { DuePreview } from '../lists/listPreviews';
import { noEntries, noGoals } from './emptyGoals';

export const dueWidget = defineWidget({
  id: 'goals.due',
  name: 'Still to do',
  sizes: ['1x1', '2x1', '2x2'],
  parse: noSettings,
  emptyState: { ...noGoals, ...noEntries },
  Preview: DuePreview,
  Component: DueTile,
});
