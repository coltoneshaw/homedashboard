import { useSyncExternalStore } from 'react';
import { sampleFreezer } from './mealsFixtures';

/**
Where something is kept.
*/
export const places = ['Freezer', 'Fridge', 'Pantry'] as const;
type Place = (typeof places)[number];

interface StockItem {
  id: string;
  name: string;
  count: number;
  place: Place;
  /**
  A whole dinner, ready to heat, so it can be picked for a day.
  */
  isMeal: boolean;
}

const starting: readonly StockItem[] = [
  ...sampleFreezer.map((meal) => ({ ...meal, place: 'Freezer' as const, isMeal: true })),
  { id: 's-broth', name: 'Chicken broth', count: 2, place: 'Pantry', isMeal: false },
  { id: 's-eggs', name: 'Eggs, dozen', count: 1, place: 'Fridge', isMeal: false },
];

const state = { items: starting };
const listeners = new Set<() => void>();

function set(next: readonly StockItem[]) {
  state.items = next;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Adds something by name, or counts more of it when it is already there.
*/
function add(name: string, place: Place = 'Freezer', count = 1, isMeal = true) {
  const existing = state.items.find((item) => item.name.toLowerCase() === name.toLowerCase());
  set(
    existing
      ? state.items.map((item) =>
          item === existing ? { ...item, count: item.count + count } : item,
        )
      : [...state.items, { id: `s-${name.toLowerCase()}`, name, count, place, isMeal }],
  );
}

/**
Changes how many there are of one thing. At zero it leaves the list.
*/
function change(id: string, by: number) {
  set(
    state.items
      .map((item) => (item.id === id ? { ...item, count: item.count + by } : item))
      .filter((item) => item.count > 0),
  );
}

/**
Puts the inventory back to the sample it starts with. For tests.
*/
export function resetStock() {
  set(starting);
}

/**
What is in the house, shared by every screen until the Meals endpoints
exist: it lasts while the app is open and starts again on reload.
*/
export function useStock() {
  const stock = useSyncExternalStore(subscribe, () => state.items);
  return {
    stock,
    add,
    take: (id: string) => {
      change(id, -1);
    },
    more: (id: string) => {
      change(id, 1);
    },
  };
}
