import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { PersonDetailList, PersonInput } from '@/lib/wire';

/**
A person as the record takes them: the id they have, or none yet, and what
is sent. The PIN typed with them is never part of it.
*/
interface Sendable {
  id: string;
  input: PersonInput;
}

/**
The family as the server keeps it, with the writes of the People section.
Each is a change of its own route, so a refusal shows where it was sent.
*/
export function usePeopleAdmin<Row>(rowsOf: (list: PersonDetailList) => readonly Row[]) {
  const rows = useQuery({
    queryKey: qk.people.sub('details'),
    queryFn: () => api('GET /people/details'),
    select: rowsOf,
  });
  const create = useChange('POST /people', (given: Sendable) => ({ body: given.input }));
  const update = useChange('PUT /people/{id}', (given: Sendable) => ({
    path: { id: Number(given.id) },
    body: given.input,
  }));
  const remove = useChange('DELETE /people/{id}', (id: string) => ({ path: { id: Number(id) } }));
  // A PIN has an endpoint of its own. It is reset once the write has settled,
  // so the PIN is not kept in the mutation's state.
  const pinChange = useChange(
    'PUT /people/{id}/pin',
    (given: { id: string; pin: string }) => ({
      path: { id: Number(given.id) },
      body: { pin: given.pin },
    }),
    { gcTime: 0 },
  );
  const clearPin = useChange('DELETE /people/{id}/pin', (id: string) => ({
    path: { id: Number(id) },
  }));

  const sendPin = async (id: string, pin: string) => {
    if (pin === '') return;
    try {
      await pinChange.mutateAsync({ id, pin });
    } finally {
      pinChange.reset();
    }
  };
  return {
    rows,
    /**
    Why the button beside a row did not work, in the server's words.
    */
    error: clearPin.error,
    isSaving:
      create.isPending ||
      update.isPending ||
      remove.isPending ||
      pinChange.isPending ||
      clearPin.isPending,
    onAdd: async (given: Sendable, pin: string) => {
      const made = await create.mutateAsync(given);
      await sendPin(String(made.id), pin);
    },
    onSave: async (given: Sendable, pin: string) => {
      await update.mutateAsync(given);
      await sendPin(given.id, pin);
    },
    onRemove: (id: string) => remove.mutateAsync(id),
    onClearPin: (id: string) => {
      clearPin.mutate(id);
    },
  };
}
