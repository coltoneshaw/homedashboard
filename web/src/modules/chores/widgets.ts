import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { GrabsSheet, GrabsTile } from './GrabsTiles';
import { MyJobsTile, MyStarsTile } from './MineTiles';
import { WeekTile } from './WeekTile';

const GRABS = 'chores.grabs';

export const grabsWidget = defineWidget({
  id: GRABS,
  name: 'Up for grabs',
  sizes: ['1x1', '1x2', '2x1'],
  parse: noSettings,
  Component: GrabsTile,
});

export const grabsSheet = defineSheet({ id: GRABS, Component: GrabsSheet });

export const myJobsWidget = defineWidget({
  id: 'chores.mine',
  name: 'My jobs',
  sizes: ['2x2', '2x3', '1x2', '1x3', '2x1'],
  isPersonal: true,
  parse: noSettings,
  Component: MyJobsTile,
});

export const myStarsWidget = defineWidget({
  id: 'chores.stars',
  name: 'My stars',
  sizes: ['2x1', '1x1'],
  isPersonal: true,
  parse: noSettings,
  Component: MyStarsTile,
});

export const weekWidget = defineWidget({
  id: 'chores.week',
  name: 'Jobs this week',
  sizes: ['2x2', '2x3', '2x1'],
  parse: noSettings,
  Component: WeekTile,
});
