import type { GoalContainer, GoalContainerList } from '@/lib/wire';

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
The containers as a tree reads, top to bottom: each one followed by the ones inside it, siblings
in the order the server sent them. One whose parent is not in the list starts its own branch.
*/
export function treeOrder(containers: readonly GoalContainer[]): GoalContainer[] {
  const ids = new Set(containers.map((container) => container.id));
  const out: GoalContainer[] = [];
  const visit = (container: GoalContainer) => {
    out.push(container);
    for (const child of containers) if (child.parentId === container.id) visit(child);
  };
  for (const container of containers) {
    if (container.parentId === undefined || !ids.has(container.parentId)) visit(container);
  }
  return out;
}
