import { createSampleStore } from '@/lib/sampleStore';
import { samplePrizes, sampleRewards } from './choresFixtures';

/**
Something stars can be spent on.
*/
export interface RewardRow {
  id: string;
  title: string;
  detail: string;
  cost: number;
  isOnWheel: boolean;
}

const wheel: readonly string[] = samplePrizes;

const rewards = createSampleStore<readonly RewardRow[]>(
  sampleRewards.map((reward) => ({ ...reward, isOnWheel: wheel.includes(reward.title) })),
);

/**
What stars buy as Admin edits it, until the Rewards endpoints exist.
*/
export function useRewardRows() {
  return [rewards.useValue(), rewards.set] as const;
}
