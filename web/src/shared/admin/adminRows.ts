import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { createSampleStore } from '@/lib/sampleStore';
import { samplePeople } from '@/shared/ds';

/**
One of the family, as a "Who" field offers them.
*/
interface PersonRow {
  id: string;
  name: string;
  color: string;
}

const sample: readonly PersonRow[] = samplePeople.map((person) => ({
  id: String(person.id),
  name: person.name,
  color: person.color,
}));

const next = createSampleStore(0);

/**
The family, for every section that asks "who": the people the server keeps,
or the sample family when there is no server to ask.
*/
export function useAdminPeople(): readonly PersonRow[] {
  const query = useQuery({
    queryKey: qk.people.list(),
    queryFn: () => api('GET /people'),
    retry: false,
    // Shorter than the default: each face's number moves at midnight, and no event names people then.
    staleTime: 30_000,
  });
  if (!query.data) return sample;
  return query.data.people.map((person) => ({
    id: String(person.id),
    name: person.name,
    color: person.color,
  }));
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
