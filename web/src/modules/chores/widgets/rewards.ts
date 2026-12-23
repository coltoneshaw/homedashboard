import { defineWidget, noSettings } from '@/shared/board';
import { RewardsPreview, RewardsTile } from './RewardsTile';

export const rewardsWidget = defineWidget({
  id: 'chores.rewards',
  name: 'What stars can buy',
  sizes: ['1x1', '2x1', '2x2'],
  parse: noSettings,
  Component: RewardsTile,
  Preview: RewardsPreview,
  // What the server sends before a parent has added any reward.
  emptyState: {
    'GET /rewards': () => ({ balance: 0, spinCost: 20, starsToSpin: 20, rewards: [] }),
  },
});
