import { defineReadyTile } from '@/shared/board';

/**
The jobs a person ticked this week, on a number tile.
*/
export const jobsThisWeek = defineReadyTile({
  id: 'chores.jobs-week',
  name: 'Jobs done this week',
  widget: 'basics.number',
  size: '1x1',
  settings: { title: 'Jobs done this week', value: 0, caption: '' },
  follows: { field: 'follow', ask: { key: 'chores.jobs_done', window: 'week' } },
  isPersonal: true,
  preview: { title: 'Jobs done this week', follow: '', value: 9, caption: 'jobs' },
});

/**
The stars the family has saved, on a number tile. The bank is the
household's, so adding it asks nothing.
*/
export const starsInTheBank = defineReadyTile({
  id: 'chores.stars-bank',
  name: 'Stars in the bank',
  widget: 'basics.number',
  size: '1x1',
  settings: { title: 'Stars in the bank', value: 0, caption: '' },
  follows: { field: 'follow', ask: { key: 'chores.stars' } },
  preview: { title: 'Stars in the bank', follow: '', value: 140, caption: 'stars' },
});
