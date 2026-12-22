import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { GrabsSheet, GrabsTile } from './GrabsTile';
import { GRABS } from './ids';

export const grabsWidget = defineWidget({
  id: GRABS,
  name: 'Up for grabs',
  sizes: ['1x1', '1x2', '2x1'],
  parse: noSettings,
  Component: GrabsTile,
});

export const grabsSheet = defineSheet({ id: GRABS, Component: GrabsSheet });
