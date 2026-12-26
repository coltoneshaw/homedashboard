import type { PlusAction } from '@/lib/wire';
import type { AddAction } from './addAction';

/**
The household's whole list as a parent edits it: every entry the server sent,
in its place, then each action this screen offers that the list does not name
yet, at the end, on unless it starts off. Saving sends all of it back, so an
entry this screen does not draw (a module that is off, an id this build does
not know) keeps its place.
*/
export function fullPlusList(
  held: readonly PlusAction[],
  adds: readonly AddAction[],
): readonly PlusAction[] {
  const named = new Set(held.map((entry) => entry.id));
  const missing = adds
    .filter((action) => !named.has(action.id))
    .map((action) => ({ id: action.id, on: action.isOffAtFirst !== true }));
  return [...held, ...missing];
}

/**
What the Add list offers, in the household's order: the actions it has on,
unknown ids left out. An empty list from the server is the default.
*/
export function orderedAdds(
  held: readonly PlusAction[],
  adds: readonly AddAction[],
): readonly AddAction[] {
  const byId = new Map(adds.map((action) => [action.id, action]));
  return fullPlusList(held, adds).flatMap((entry) => {
    const action = byId.get(entry.id);
    return action && entry.on ? [action] : [];
  });
}

/**
The list with one drawn entry moved past the next drawn entry before
(`-1`) or after (`1`) it. Entries this screen does not draw stay where they
are.
*/
export function movedPlusList(
  list: readonly PlusAction[],
  drawn: ReadonlySet<string>,
  id: string,
  step: -1 | 1,
): readonly PlusAction[] {
  const from = list.findIndex((entry) => entry.id === id);
  if (from === -1) return list;
  let to = from + step;
  while (to >= 0 && to < list.length && !drawn.has(list[to]?.id ?? '')) to += step;
  const moving = list[from];
  const other = list[to];
  if (moving === undefined || other === undefined) return list;
  const next = [...list];
  next[from] = other;
  next[to] = moving;
  return next;
}

/**
The list with one entry turned on or off, everything else as it was.
*/
export function switchedPlusList(
  list: readonly PlusAction[],
  id: string,
  isOn: boolean,
): readonly PlusAction[] {
  return list.map((entry) => (entry.id === id ? { id, on: isOn } : entry));
}
