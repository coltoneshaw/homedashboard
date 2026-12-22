import { defineWidget, noSettings } from '@/shared/board';
import { MyJobsTile } from './MyJobsTile';

export const myJobsWidget = defineWidget({
  id: 'chores.mine',
  name: 'My jobs',
  sizes: ['2x2', '2x3', '1x2', '1x3', '2x1'],
  isPersonal: true,
  parse: noSettings,
  Component: MyJobsTile,
});
