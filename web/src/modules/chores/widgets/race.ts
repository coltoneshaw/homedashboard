import { defineWidget, noSettings } from '@/shared/board';
import { noChores } from './noChores';
import { RacePreview, RaceTile } from './RaceTile';

export const raceWidget = defineWidget({
  id: 'chores.race',
  name: 'Star race',
  sizes: ['2x1', '1x1', '4x1'],
  parse: noSettings,
  emptyState: noChores,
  Preview: RacePreview,
  Component: RaceTile,
});
