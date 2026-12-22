import { MoreForParentsLine, useFrame, WidgetTile } from '@/shared/board';
import { MoreForParents } from '@/shared/ds';
import { useGoalList } from './api/useGoalList';

/**
What is kept behind the parent PIN, said as the platform says it: one line,
drawn only when the server left something out for this reader. It names no
goal and counts none. With nothing left out there is no tile; loading and a failed read are drawn
as they are on every tile.
*/
export function KeptTile() {
  const personId = useFrame()?.personId;
  const list = useGoalList({ state: 'active', ...(personId !== undefined && { personId }) });
  if (list.data && !list.data.isMoreForParents) return null;
  return (
    <WidgetTile label="Kept goals" emphasis="quiet" query={list}>
      {() => <MoreForParentsLine isMore form="tile" />}
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile.
*/
export function KeptPreview() {
  return (
    <WidgetTile label="Kept goals" emphasis="quiet">
      <MoreForParents form="tile" onAsk={() => undefined} />
    </WidgetTile>
  );
}
