import { defineWidget, noSettings } from '@/shared/board';
import { HistoryTile } from './HistoryTile';
import { noChores } from './noChores';

export const historyWidget = defineWidget({
  id: 'chores.history',
  name: 'Last four weeks',
  sizes: ['2x1'],
  parse: noSettings,
  emptyState: noChores,
  Component: HistoryTile,
});
