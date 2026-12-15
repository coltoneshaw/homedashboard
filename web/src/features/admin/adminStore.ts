import { useSyncExternalStore } from 'react';
import { startingAdmin } from './adminFixtures';
import type { AdminState, PersonRow } from './adminFixtures';

const store = { state: startingAdmin, next: 0 };
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Puts Admin back to the sample it starts with. For tests.
*/
export function resetAdmin() {
  store.state = startingAdmin;
  store.next = 0;
  for (const listener of listeners) listener();
}

/**
One part of what Admin keeps, and a way to replace it. It is shared by every
section until the endpoints exist: it lasts while the app is open and starts
again on reload.
*/
export function useAdmin<Key extends keyof AdminState>(key: Key) {
  const value = useSyncExternalStore(subscribe, () => store.state[key]);
  const set = (next: AdminState[Key]) => {
    store.state = { ...store.state, [key]: next };
    for (const listener of listeners) listener();
  };
  return [value, set] as const;
}

/**
Add, save and remove for a list of rows, in the shape the table wants.
*/
export function rowActions<Row extends { id: string }>(
  rows: readonly Row[],
  set: (next: readonly Row[]) => void,
) {
  return {
    onAdd: (row: Row) => {
      store.next += 1;
      set([...rows, { ...row, id: `a-${store.next}` }]);
    },
    onSave: (row: Row) => {
      set(rows.map((existing) => (existing.id === row.id ? row : existing)));
    },
    onRemove: (id: string) => {
      set(rows.filter((row) => row.id !== id));
    },
  };
}

/**
People as choices for a "Who" field, with an optional first choice for nobody in particular.
*/
export function personChoices(people: readonly PersonRow[], nobody?: string) {
  const choices = people.map((person) => ({ value: person.id, label: person.name }));
  return nobody === undefined ? choices : [{ value: '', label: nobody }, ...choices];
}
