import { useBoardLayout } from '@/shared/board';
import type { Goal as WireGoal } from '@/lib/wire';
import type { Placement } from '@/shared/board';
import type { TileSize } from '@/shared/ds';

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

const sizeOfShape: Record<WireGoal['shape'], TileSize> = {
  steps: '2x2',
  date: '2x1',
  total: '1x1',
  level: '1x1',
};

/**
The size a goal's tile starts at, from what the goal is.
*/
export function sizeOfGoal(goal: Pick<WireGoal, 'shape'>): TileSize {
  return sizeOfShape[goal.shape];
}

/**
A real goal's tile on a board: keyed by its series, so a repeat keeps its place.
*/
function goalTilePlacement(goal: Pick<WireGoal, 'seriesId' | 'shape'>): Placement {
  return {
    id: `${GOAL_TILE}:${goal.seriesId}`,
    widget: GOAL_TILE,
    size: sizeOfGoal(goal),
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
A tile for each goal's series with the moment its first goal was made, in a steady order:
the pillar's name, then the goal's.
*/
export function goalTilesMade(
  goals: readonly WireGoal[],
): readonly { placement: Placement; madeAt: string }[] {
  const first = new Map<number, WireGoal>();
  for (const goal of goals) {
    const seen = first.get(goal.seriesId);
    if (!seen || Date.parse(goal.createdAt) < Date.parse(seen.createdAt))
      first.set(goal.seriesId, goal);
  }
  const pillar = (goal: WireGoal) => goal.containerPath.at(-1)?.name ?? '';
  return [...first.values()]
    .toSorted((a, b) => pillar(a).localeCompare(pillar(b)) || a.title.localeCompare(b.title))
    .map((goal) => ({ placement: goalTilePlacement(goal), madeAt: goal.createdAt }));
}

/**
The main goals page's layout. Any screen can ask for it, to put a goal on that page or take it off.
A board nobody has arranged shows `defaults`: every goal the reader may see. One that has been
arranged also shows a tile for each goal made since it was last saved (`added`).
*/
export function useGoalsHome(
  defaults: readonly Placement[] = [],
  added: readonly { placement: Placement; madeAt: string }[] = [],
) {
  return useBoardLayout('goals', { defaults, added });
}

/**
One person's goals page: every goal of theirs, in the order and shapes the family gave them.
*/
export function usePersonGoals(personId: number | undefined, follows: readonly Placement[]) {
  return useBoardLayout(`goals.person.${personId ?? 'nobody'}`, { defaults: [], follows });
}
