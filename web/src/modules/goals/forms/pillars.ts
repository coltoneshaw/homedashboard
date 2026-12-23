import type { GoalContainer } from '@/lib/wire';

const NO_BREAK_SPACE = '\u{A0}';

/**
What a child pillar's name starts with in a choice: spaces a select keeps.
*/
export const INDENT = NO_BREAK_SPACE.repeat(3);

/**
The pillars as a choice, each child under its parent and indented by its own
name, so "Time with the kids" under "Getting outside" is not read as one pillar.
The top container, the year, and its children sit flush. A container whose
parent is not in the list starts a branch of its own: flush, its children one
step in, each in order beneath it.
*/
export function pillarOptions(
  containers: readonly GoalContainer[],
): { value: string; label: string }[] {
  const ids = new Set(containers.map((each) => each.id));
  const options: { value: string; label: string }[] = [];
  const walk = (each: GoalContainer, steps: number) => {
    options.push({
      value: String(each.id),
      label: `${INDENT.repeat(Math.max(0, steps))}${each.name}`,
    });
    // Under the year the pillars are flush; under any other the steps count.
    const next = each.parentId === undefined ? steps : steps + 1;
    const children = containers.filter((other) => other.parentId === each.id);
    for (const child of children) walk(child, next);
  };
  const roots = containers.filter((each) => each.parentId === undefined || !ids.has(each.parentId));
  for (const root of roots) walk(root, 0);
  return options;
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
