import { useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import type { GoalProgress } from './parts/goalProgress';
import { sampleGoals } from './goalsFixtures';
import type { Goal } from './goalsFixtures';

/**
The ids of the goals module's widgets and sheets.
*/
export const GOAL_TILE = 'goals.goal';
export const YEAR_TILE = 'goals.year';
export const KEPT_TILE = 'goals.kept';
export const GOAL_SHEET = 'goals.goal';

/**
The shapes a goal's tile can take.
*/
export const goalSizes = ['1x1', '2x1', '1x2', '2x2'] as const satisfies readonly TileSize[];

/**
The tile shape a goal starts with, from what its drawing needs.
*/
function shapeOf(progress: GoalProgress): TileSize {
  if (progress.kind === 'plan') return '2x2';
  if (progress.kind === 'group') return '1x2';
  if (progress.kind === 'time') return '2x1';
  if (progress.kind === 'rhythm' && progress.marks.length > 7) return '2x1';
  return '1x1';
}

/**
A goal's tile on a board.
*/
export function goalPlacement(goal: Pick<Goal, 'id' | 'progress' | 'shape'>): Placement {
  return {
    id: `${GOAL_TILE}:${goal.id}`,
    widget: GOAL_TILE,
    size: goal.shape ?? shapeOf(goal.progress),
    settings: { goalId: goal.id },
  };
}

const kept: Placement = { id: KEPT_TILE, widget: KEPT_TILE, size: '1x1' };

/**
The main goals page as it starts: the year's word, the goals the plan puts
up front, and the count of what stays behind the PIN.
*/
const homeDefaults: readonly Placement[] = [
  { id: YEAR_TILE, widget: YEAR_TILE, size: '2x1' },
  ...sampleGoals
    .filter((goal) => goal.isOnHome === true && goal.isParentsOnly !== true)
    .map((goal) => goalPlacement(goal)),
  kept,
];

/**
The main goals page's layout. Any screen can ask for it, to put a goal on that page or take it off.
*/
export function useGoalsHome() {
  return useBoardLayout('goals', { defaults: homeDefaults });
}

/**
One person's goals page: every goal of theirs, in the order and shapes the family gave them.
*/
export function usePersonGoals(personId: number | undefined, goals: readonly Goal[]) {
  const theirs =
    personId === undefined
      ? []
      : [
          ...goals
            .filter((goal) => goal.ownerIds.includes(personId) && goal.isParentsOnly !== true)
            .map((goal) => goalPlacement(goal)),
          kept,
        ];
  return useBoardLayout(`goals.person.${personId ?? 'nobody'}`, { defaults: [], follows: theirs });
}
