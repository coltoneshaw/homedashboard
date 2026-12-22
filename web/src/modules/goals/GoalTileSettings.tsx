import { useFrame } from '@/shared/board';
import { GoalSettings } from './parts/GoalSettings';
import { displaysFor } from './parts/goalProgress';
import { goalTypeOf } from './parts/goalTypes';
import { displayOf, hasHistory } from './goalDisplay';
import { goalPlacement, useGoalsHome } from './goalsBoard';
import type { Goal } from './goalsFixtures';
import { useGoals } from './goalsStore';

/**
How one goal shows, wired to where each answer is kept: its shape belongs
to the tile it is on, being on the main page belongs to that page's
layout, and the rest belongs to the goal. The same panel in a tile's
settings and in the opened goal.
*/
export function GoalTileSettings({ goal }: { goal: Goal }) {
  const { goals, links, configure } = useGoals();
  const frame = useFrame();
  const home = useGoalsHome();
  const placement = goalPlacement(goal);
  // Inside a tile the shape is that tile's. In the opened goal it is the main page's tile.
  const size = frame?.placement.size ?? home.items.find((each) => each.id === placement.id)?.size;
  const groups = goals
    .filter((each) => each.progress.kind === 'group')
    .map((each) => ({ id: each.id, title: each.title }));
  return (
    <GoalSettings
      title={goal.title}
      {...(size ? { size } : {})}
      display={displayOf(goal)}
      displays={displaysFor(goal.progress, hasHistory(goal))}
      isOnHome={home.has(placement.id)}
      isParentsOnly={goal.isParentsOnly === true}
      {...(goal.progress.kind === 'group' ? {} : { groups })}
      {...(goal.parentId ? { groupId: goal.parentId } : {})}
      links={links.filter((link) => link.type === goalTypeOf(goal.progress))}
      {...(goal.linkId ? { linkId: goal.linkId } : {})}
      onChange={(change) => {
        const { size: shape, isOnHome } = change;
        if (shape !== undefined && frame) frame.onResize(shape);
        else if (shape !== undefined) home.resize(placement.id, shape);
        else if (isOnHome === true) home.add(placement);
        else if (isOnHome === false) home.remove(placement.id);
        configure(goal.id, change);
      }}
    />
  );
}
