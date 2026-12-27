import { defineReadyTile } from '@/shared/board';

/**
How full one savings category is, on a progress tile: adding it asks which,
from the categories that build up the server gives this reader.
*/
export const savingsGoal = defineReadyTile({
  id: 'money.savings-goal',
  name: 'Savings goal',
  widget: 'basics.progress',
  size: '1x1',
  settings: { title: '', done: 0, of: 100, drawing: 'ring' },
  follows: { field: 'follow', ask: { key: 'money.share' } },
  asks: { field: 'category', question: 'Which category?', tags: ['pot'] },
  preview: { title: '', follow: '', done: 0, of: 100, drawing: 'ring' },
  sample: { value: 74, words: 'of the way', status: { tone: 'quiet', words: 'On track' } },
});

/**
One account's balance, on a number tile, for parents: the server sends the
accounts to them alone.
*/
export const balance = defineReadyTile({
  id: 'money.balance',
  name: 'Balance',
  widget: 'basics.number',
  size: '1x1',
  settings: { title: '', value: 0, caption: '' },
  follows: { field: 'follow', ask: { key: 'money.balance' } },
  asks: { field: 'account', question: 'Which account?' },
  preview: { title: '', follow: '', value: 0, caption: '' },
  sample: { value: 4250 },
});
