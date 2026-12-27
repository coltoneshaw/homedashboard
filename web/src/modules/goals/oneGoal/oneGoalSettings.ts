import type { Goal } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { useGoalList, useReadGoalList } from '../api/useGoalList';

/**
What every one-goal tile keeps: the goal's series, so the tile carries on when the goal repeats.
*/
export interface OneGoalSettings {
  seriesId: number;
}

/**
Reads a tile's settings and never throws.
*/
export function parseOneGoal(raw: unknown): OneGoalSettings {
  const id = typeof raw === 'object' && raw !== null && 'seriesId' in raw ? raw.seriesId : 0;
  return { seriesId: typeof id === 'number' && Number.isSafeInteger(id) && id > 0 ? id : 0 };
}

/**
The goal a card in the gallery is for, from the list of goals the gallery
already read: no read of its own. Undefined when the list has no such goal.
*/
export function useListedGoal(seriesId: number): Goal | undefined {
  const { data } = useReadGoalList({ state: 'active' });
  return seriesId > 0 ? data?.goals.find((goal) => goal.seriesId === seriesId) : undefined;
}

/**
The goals a one-goal tile may be put on, as choices in the gallery: every goal that is still going and that the tile has something to say about.
*/
export function useOneGoalChoices(
  widget: string,
  size: TileSize,
  isSuited: (goal: Goal) => boolean,
) {
  const { data } = useGoalList({ state: 'active' });
  return (data?.goals ?? [])
    .filter((goal) => isSuited(goal))
    .map((goal) => ({
      id: `${widget}:${String(goal.seriesId)}`,
      label: goal.title,
      size,
      settings: { seriesId: goal.seriesId },
    }));
}
