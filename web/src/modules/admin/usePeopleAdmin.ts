import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { PersonDetailList, PersonInput } from '@/lib/wire';

/**
What the People section needs of a person to send them: the input for the
record, and the PIN typed with it, if any.
*/
interface Sendable {
  id: string;
  input: PersonInput;
  pin: string;
}

/**
The family as the server keeps it, with the writes of the People section.
Each is a change of its own route, so a refusal shows where it was sent.
*/
export function usePeopleAdmin<Row>(rowsOf: (list: PersonDetailList) => readonly Row[]) {
  const rows = useQuery({
    queryKey: qk.people.list(),
    queryFn: () => api('GET /people/details'),
    select: rowsOf,
  });
  const create = useChange('POST /people', (given: Sendable) => ({ body: given.input }));
  const update = useChange('PUT /people/{id}', (given: Sendable) => ({
    path: { id: Number(given.id) },
    body: given.input,
  }));
  const remove = useChange('DELETE /people/{id}', (id: string) => ({ path: { id: Number(id) } }));
  // A PIN has an endpoint of its own, and nothing of it is kept once sent.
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
    if (pin !== '') await pinChange.mutateAsync({ id, pin });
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
    onAdd: async (given: Sendable) => {
      const made = await create.mutateAsync(given);
      await sendPin(String(made.id), given.pin);
    },
    onSave: async (given: Sendable) => {
      await update.mutateAsync(given);
      await sendPin(given.id, given.pin);
    },
    onRemove: (id: string) => remove.mutateAsync(id),
    onClearPin: (id: string) => {
      clearPin.mutate(id);
    },
  };
}
