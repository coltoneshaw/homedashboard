import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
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
  const [pinLeft, setPinLeft] = useState<string>();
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
    isSaving:
      create.isPending ||
      update.isPending ||
      remove.isPending ||
      pinChange.isPending ||
      clearPin.isPending,
    /**
    Said when a person was added but their PIN was refused or canceled.
    The person exists, so the form closes and their row offers the PIN again;
    another Save would add a second person.
    */
    pinLeft,
    onAdd: async (given: Sendable, pin: string) => {
      setPinLeft(undefined);
      const made = await create.mutateAsync(given);
      try {
        await sendPin(String(made.id), pin);
      } catch (error: unknown) {
        const why = error instanceof Error ? error.message : 'It did not save.';
        setPinLeft(`${given.input.name} was added. Their PIN was not set. ${why}`);
      }
    },
    onSave: async (given: Sendable, pin: string) => {
      setPinLeft(undefined);
      await update.mutateAsync(given);
      await sendPin(given.id, pin);
    },
    onRemove: (id: string) => remove.mutateAsync(id),
    /**
    Takes a person's PIN away. Returns the request, so the question that asked
    stays open with the server's sentence when it is refused.
    */
    onClearPin: (id: string) => clearPin.mutateAsync(id),
  };
}
