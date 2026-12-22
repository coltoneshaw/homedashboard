import { defineWidget, noSettings } from '@/shared/board';
import { SummaryPreview, SummaryTile } from '../SummaryTile';
import { noGoals } from './emptyGoals';

export const summaryWidget = defineWidget({
  id: 'goals.summary',
  name: 'How we are doing',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  emptyState: noGoals,
  Preview: SummaryPreview,
  Component: SummaryTile,
});
