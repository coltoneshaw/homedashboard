import { defineWidget } from '@/shared/board';
import { AboutTile } from '../oneGoal/AboutTile';
import { parseOneGoal, useOneGoalChoices } from '../oneGoal/oneGoalSettings';
import { AboutPreview } from '../oneGoal/Previews';
import { noBudget } from './noBudget';

/**
about0
*/
export const aboutWidget = defineWidget({
  id: 'goals.about',
  name: 'About this goal',
  sizes: ['1x1', '2x1'],
  parse: parseOneGoal,
  useChoices: () => useOneGoalChoices('goals.about', '1x1', () => true),
  emptyState: { ...noBudget, 'GET /goal-types': () => ({ types: [] }) },
  Preview: AboutPreview,
  Component: AboutTile,
});
