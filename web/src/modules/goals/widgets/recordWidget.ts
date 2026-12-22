import { defineWidget } from '@/shared/board';
import { RecordTile } from '../oneGoal/RecordTile';
import { parseOneGoal, useOneGoalChoices } from '../oneGoal/oneGoalSettings';
import { RecordPreview } from '../oneGoal/Previews';
import { noBudget } from './noBudget';

/**
record0
*/
export const recordWidget = defineWidget({
  id: 'goals.record',
  name: 'Record',
  sizes: ['2x1', '2x2'],
  parse: parseOneGoal,
  useChoices: () =>
    useOneGoalChoices('goals.record', '2x1', (goal) =>
      goal.tracks.some((track) => (track.record?.marks.length ?? 0) > 0),
    ),
  emptyState: noBudget,
  Preview: RecordPreview,
  Component: RecordTile,
});
