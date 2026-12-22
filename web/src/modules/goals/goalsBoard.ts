import { useBoardLayout } from '@/shared/board';
import type { Goal as WireGoal } from '@/lib/wire';
import type { Placement } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import type { GoalProgress } from './parts/goalProgress';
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
export const goalSizes = ['1x1', '2x1', '2x2'] as const satisfies readonly TileSize[];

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

const sizeOfShape: Record<WireGoal['shape'], TileSize> = {
  steps: '2x2',
  date: '2x1',
  total: '1x1',
  level: '1x1',
};

/**
A real goal's tile on a board: keyed by its series, so a repeat keeps its place.
*/
function goalTilePlacement(goal: Pick<WireGoal, 'seriesId' | 'shape'>): Placement {
  return {
    id: `${GOAL_TILE}:${goal.seriesId}`,
    widget: GOAL_TILE,
    size: sizeOfShape[goal.shape],
    settings: { seriesId: goal.seriesId },
  };
}

const kept: Placement = { id: KEPT_TILE, widget: KEPT_TILE, size: '1x1' };

/**
The tiles of the goals a reader may see, one per series, with the count of what stays behind the PIN last.
*/
export function goalPlacements(
  goals: readonly WireGoal[],
  { isMoreForParents, withYear }: { isMoreForParents: boolean; withYear: boolean },
): readonly Placement[] {
  const seen = new Set<number>();
  const tiles: Placement[] = [];
  for (const goal of goals) {
    if (seen.has(goal.seriesId)) continue;
    seen.add(goal.seriesId);
    tiles.push(goalTilePlacement(goal));
  }
  return [
    ...(withYear ? [{ id: YEAR_TILE, widget: YEAR_TILE, size: '2x1' } satisfies Placement] : []),
    ...tiles,
    ...(isMoreForParents ? [kept] : []),
  ];
}

/**
The main goals page's layout. Any screen can ask for it, to put a goal on that page or take it off.
A board nobody has arranged shows `defaults`: every goal the reader may see.
*/
export function useGoalsHome(defaults: readonly Placement[] = []) {
  return useBoardLayout('goals', { defaults });
}

/**
One person's goals page: every goal of theirs, in the order and shapes the family gave them.
*/
export function usePersonGoals(personId: number | undefined, follows: readonly Placement[]) {
  return useBoardLayout(`goals.person.${personId ?? 'nobody'}`, { defaults: [], follows });
}
