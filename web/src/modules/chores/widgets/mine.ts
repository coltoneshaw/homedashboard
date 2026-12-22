import { defineWidget, noSettings } from '@/shared/board';
import { MyJobsTile, MyJobsPreview } from './MyJobsTile';
import { noChores } from './emptyBoard';

export const myJobsWidget = defineWidget({
  id: 'chores.mine',
  name: 'My jobs',
  sizes: ['1x1', '2x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  emptyState: noChores,
  Preview: MyJobsPreview,
  Component: MyJobsTile,
});
