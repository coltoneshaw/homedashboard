import type { AddAction } from './addAction';
import { useRegistry } from './registry';
import { useShouldShowParentButtons } from './useShouldShowParentButtons';

/**
What the dock's Add list shows this reader: every module that is on, less
what starts off and, where a parent's buttons do not show, what only a
parent adds. In the registry's order.
*/
export function useAddList(): readonly AddAction[] {
  const { adds } = useRegistry();
  const isParent = useShouldShowParentButtons();
  return adds.filter(
    (action) => action.isOffAtFirst !== true && (action.who === 'anyone' || isParent),
  );
}
