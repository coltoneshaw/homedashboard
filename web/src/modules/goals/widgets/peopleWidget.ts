import { defineWidget } from '@/shared/board';
import { PeopleTile } from '../oneGoal/PeopleTile';
import { parseOneGoal, useOneGoalChoices } from '../oneGoal/oneGoalSettings';
import { PeoplePreview } from '../oneGoal/Previews';
import { noBudget } from './noBudget';

/**
people0
*/
export const peopleWidget = defineWidget({
  id: 'goals.people',
  name: 'People',
  sizes: ['1x1', '2x1'],
  parse: parseOneGoal,
  useChoices: () => useOneGoalChoices('goals.people', '1x1', (goal) => goal.tracks.length > 1),
  emptyState: noBudget,
  Preview: PeoplePreview,
  Component: PeopleTile,
});
