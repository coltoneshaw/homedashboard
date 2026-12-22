import { defineWidget, noSettings } from '@/shared/board';
import { DatesPreview, DatesTile } from '../DatesTile';
import { noGoals } from './emptyGoals';

export const datesWidget = defineWidget({
  id: 'goals.dates',
  name: 'Coming up',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: noGoals,
  Preview: DatesPreview,
  Component: DatesTile,
});
