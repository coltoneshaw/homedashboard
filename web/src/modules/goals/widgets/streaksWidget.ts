import { defineWidget, noSettings } from '@/shared/board';
import { StreaksPreview, StreaksTile } from '../StreaksTile';
import { noGoals } from './emptyGoals';

export const streaksWidget = defineWidget({
  id: 'goals.streaks',
  name: 'Streaks',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: noGoals,
  Preview: StreaksPreview,
  Component: StreaksTile,
});
