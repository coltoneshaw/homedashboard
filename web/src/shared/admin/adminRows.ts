import { createSampleStore } from '@/lib/sampleStore';
import { samplePeople } from '@/shared/ds';

/**
A profile as Admin edits it.
*/
export interface PersonRow {
  id: string;
  name: string;
  color: string;
  role: string;
  birthday: string;
  /**
  Empty when no PIN is set.
  */
  pin: string;
}

const profiles: Readonly<Record<number, Pick<PersonRow, 'role' | 'birthday' | 'pin'>>> = {
  1: { role: 'Adult', birthday: 'March 9', pin: '2580' },
  2: { role: 'Adult', birthday: 'July 22', pin: '1379' },
  3: { role: 'Kid', birthday: 'May 2', pin: '' },
  4: { role: 'Kid', birthday: 'October 30', pin: '' },
};

const people = createSampleStore<readonly PersonRow[]>(
  samplePeople.map((person) => ({
    id: String(person.id),
    name: person.name,
    color: person.color,
    role: profiles[person.id]?.role ?? 'Kid',
    birthday: profiles[person.id]?.birthday ?? '',
    pin: profiles[person.id]?.pin ?? '',
  })),
);

const next = createSampleStore(0);

/**
The family as Admin keeps it, and a way to replace it. Every section that
asks "who" reads this list, until the People endpoints fill it.
*/
export function useAdminPeople() {
  return [people.useValue(), people.set] as const;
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
      next.set(next.get() + 1);
      set([...rows, { ...row, id: `a-${next.get()}` }]);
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
export function personChoices(list: readonly PersonRow[], nobody?: string) {
  const choices = list.map((person) => ({ value: person.id, label: person.name }));
  return nobody === undefined ? choices : [{ value: '', label: nobody }, ...choices];
}
