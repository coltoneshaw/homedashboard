import { defineWidget, noSettings } from '@/shared/board';
import { KEPT_TILE } from '../goalsBoard';
import { KeptTile } from '../KeptTile';
import { noBudget } from './noBudget';

export const keptWidget = defineWidget({
  id: KEPT_TILE,
  name: 'Goals behind the PIN',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: noBudget,
  Component: KeptTile,
});
