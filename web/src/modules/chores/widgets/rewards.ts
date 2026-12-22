import { defineWidget, noSettings } from '@/shared/board';
import { RewardsTile } from './RewardsTile';

export const rewardsWidget = defineWidget({
  id: 'chores.rewards',
  name: 'What stars can buy',
  sizes: ['2x2', '2x1', '1x2', '3x1'],
  parse: noSettings,
  Component: RewardsTile,
});
