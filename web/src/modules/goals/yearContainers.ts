import type { GoalContainer, GoalContainerList } from '@/lib/wire';

type BadgeTone = 'plain' | 'good' | 'attention' | 'urgent';

/**
The year and its parts, read from the containers the server sent: the top
container is the year, the ones directly under it are its parts of life.
*/
export function yearOf(list: GoalContainerList): {
  year: GoalContainer | undefined;
  pillars: GoalContainer[];
} {
  const year = list.containers.find((container) => container.parentId === undefined);
  const pillars = list.containers
    .filter((container) => year !== undefined && container.parentId === year.id)
    .toSorted((a, b) => a.sortOrder - b.sortOrder);
  return { year, pillars };
}

/**
Every part of the year the family can see, in the order the server sent them: the containers
under the year at any depth, and the ones set beside it. The year itself is not one.
*/
export function partsOf(list: GoalContainerList): GoalContainer[] {
  const { year } = yearOf(list);
  return list.containers.filter((container) => container.id !== year?.id);
}

/**
The badge tone for a part of a roll-up's chip.
*/
export const rollupTones: Record<GoalContainer['rollup']['tone'], BadgeTone> = {
  quiet: 'plain',
  calm: 'plain',
  good: 'good',
  attention: 'attention',
  alert: 'urgent',
};
