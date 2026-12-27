import { defineWidget, noSettings } from '@/shared/board';
import { KEPT_TILE } from '../goalsBoard';
import { KeptPreview, KeptTile } from '../KeptTile';
import { noGoals } from './emptyGoals';

export const keptWidget = defineWidget({
  id: KEPT_TILE,
  name: 'Kept goals',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: noGoals,
  Preview: KeptPreview,
  Component: KeptTile,
});
