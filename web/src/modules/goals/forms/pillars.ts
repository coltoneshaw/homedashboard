import type { GoalContainer } from '@/lib/wire';

/**
The pillars as a choice, each child under its parent and indented by its own
name, so "Time with the kids" under "Getting outside" is not read as one pillar.
The top container, the year, is not a choice's heading: its children sit flush.
*/
export function pillarOptions(
  containers: readonly GoalContainer[],
): { value: string; label: string }[] {
  const childrenOf = (id: number | undefined) => containers.filter((each) => each.parentId === id);
  const ordered: GoalContainer[] = [];
  const walk = (parent: number | undefined) => {
    for (const each of childrenOf(parent)) {
      ordered.push(each);
      walk(each.id);
    }
  };
  walk(undefined);
  // Anything the walk did not reach (a parent that is not in the list) still shows.
  for (const each of containers) if (!ordered.includes(each)) ordered.push(each);
  const rootDepth = containers.find((each) => each.parentId === undefined)?.depth ?? 1;
  return ordered.map((each) => ({
    value: String(each.id),
    label: `${'\u00A0\u00A0\u00A0'.repeat(Math.max(0, each.depth - rootDepth - 1))}${each.name}`,
  }));
}

/**
A pillar's own name and, when it sits under another pillar, that one's name.
*/
export function pillarNames(container: GoalContainer | undefined): {
  name: string;
  parent?: string;
} {
  if (!container) return { name: '' };
  const way = container.path.slice(1).map((part) => part.name);
  const parent = way.length > 1 ? way.at(-2) : undefined;
  return { name: container.name, ...(parent && { parent }) };
}
