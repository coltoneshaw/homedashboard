import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { GrabsPreview, GrabsSheet, GrabsTile } from './GrabsTile';
import { GRABS } from './ids';
import { noChores } from './noChores';

export const grabsWidget = defineWidget({
  id: GRABS,
  name: 'Up for grabs',
  sizes: ['1x1', '1x2', '2x1'],
  parse: noSettings,
  emptyState: noChores,
  Preview: GrabsPreview,
  Component: GrabsTile,
});

export const grabsSheet = defineSheet({ id: GRABS, Component: GrabsSheet });
