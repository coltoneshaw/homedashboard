import type { AddAction } from './addAction';
import { orderedAdds } from './plusOrder';
import { useRegistry } from './registry';
import { usePlusList } from './usePlusList';
import { useShouldShowParentButtons } from './useShouldShowParentButtons';

/**
What the dock's Add list shows this reader: the household's order and what it
has on, from the modules that are on, less what only a parent adds where a
parent's buttons do not show. Until the household's list is read, the
default order.
*/
export function useAddList(): readonly AddAction[] {
  const { adds } = useRegistry();
  const held = usePlusList().data?.actions ?? [];
  const isParent = useShouldShowParentButtons();
  return orderedAdds(held, adds).filter((action) => action.who === 'anyone' || isParent);
}
