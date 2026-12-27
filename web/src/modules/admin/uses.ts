import type { Uses } from '@/lib/wire';

function counted(count: number, one: string, many: string) {
  return `${String(count)} ${count === 1 ? one : many}`;
}

/**
The count line: "3 goals and 2 tiles use this". Empty when nothing does.
*/
export function usesLine({ goals, hiddenGoals, tiles }: Uses) {
  const goalCount = goals.length + hiddenGoals;
  const parts = [
    goalCount > 0 ? counted(goalCount, 'goal', 'goals') : '',
    tiles > 0 ? counted(tiles, 'tile', 'tiles') : '',
  ].filter(Boolean);
  if (parts.length === 0) return '';
  const isOne = goalCount + tiles === 1;
  return `${parts.join(' and ')} ${isOne ? 'uses' : 'use'} this`;
}

/**
Whether anything uses it, so there is something to ask.
*/
export function isUsed(uses: Uses) {
  return uses.goals.length + uses.hiddenGoals + uses.tiles > 0;
}

/**
Several things' uses as one: each goal once, the hidden and the tiles added.
*/
export function mergeUses(all: readonly Uses[]): Uses {
  const goals = all
    .flatMap((uses) => uses.goals)
    .filter((goal, index, every) => every.findIndex((each) => each.id === goal.id) === index);
  return {
    goals,
    hiddenGoals: all.reduce((sum, uses) => sum + uses.hiddenGoals, 0),
    tiles: all.reduce((sum, uses) => sum + uses.tiles, 0),
  };
}
