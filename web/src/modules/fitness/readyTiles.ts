import { defineReadyTile } from '@/shared/board';

/**
A person's miles run this week, on a number tile.
*/
export const milesThisWeek = defineReadyTile({
  id: 'fitness.miles-week',
  name: 'Miles this week',
  widget: 'basics.number',
  size: '1x1',
  settings: { title: 'Miles this week', value: 0, caption: '' },
  follows: { field: 'follow', ask: { key: 'fitness.miles', window: 'week' } },
  isPersonal: true,
  preview: { title: 'Miles this week', follow: '', value: 12, caption: 'miles' },
});
