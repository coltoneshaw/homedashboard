import { createSampleStore } from '@/lib/sampleStore';
import { sampleChores, samplePrizes, sampleRewards } from './choresFixtures';

/**
A job on the chore list.
*/
export interface ChoreRow {
  id: string;
  title: string;
  personId: string;
  cadence: string;
  stars: number;
}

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

export const cadences = ['Weekly', 'Monthly'] as const;

const wheel: readonly string[] = samplePrizes;

const chores = createSampleStore<readonly ChoreRow[]>(
  sampleChores.flatMap((person) => [
    ...person.weekly.map((job) => ({ ...job, personId: String(person.id), cadence: 'Weekly' })),
    ...person.monthly.map((job) => ({ ...job, personId: String(person.id), cadence: 'Monthly' })),
  ]),
);

const rewards = createSampleStore<readonly RewardRow[]>(
  sampleRewards.map((reward) => ({ ...reward, isOnWheel: wheel.includes(reward.title) })),
);

/**
The job list as Admin edits it, until the Chores endpoints exist.
*/
export function useChoreRows() {
  return [chores.useValue(), chores.set] as const;
}

/**
What stars buy as Admin edits it, until the Rewards endpoints exist.
*/
export function useRewardRows() {
  return [rewards.useValue(), rewards.set] as const;
}
