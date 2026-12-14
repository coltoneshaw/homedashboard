import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiJson, apiVoid } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PersonDetail, PersonInput, SetPin } from '@/lib/wire';

/**
Adds a person. Every list of people is asked for again.
*/
export function useCreatePerson() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: PersonInput) => apiJson<PersonDetail>('POST', '/people', input),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.people.all() }),
  });
}

/**
Changes a person. The server refuses a change of role or sign-in name for
another parent who has a PIN, with a 403 and "Only {name} can change this."
*/
export function useUpdatePerson() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: number; input: PersonInput }) =>
      apiJson<PersonDetail>('PUT', `/people/${id}`, input),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.people.all() }),
  });
}

/**
Removes a person for good. The server refuses with a 409 while anything
still belongs to them.
*/
export function useDeletePerson() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => apiVoid('DELETE', `/people/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: qk.people.all() }),
  });
}

/**
Sets or removes a person's PIN: `pin` to set it, null to remove it. Either one
ends that person's PIN sessions on every screen, this one included when the
PIN is the signed-in parent's own, so the session is asked for again as well.
The server refuses another parent's PIN with a 403.
*/
export function useChangePersonPin() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, pin }: { id: number; pin: string | null }) => {
      if (pin === null) return apiVoid('DELETE', `/people/${id}/pin`);
      const body: SetPin = { pin };
      return apiVoid('PUT', `/people/${id}/pin`, body);
    },
    onSuccess: () =>
      Promise.all([
        client.invalidateQueries({ queryKey: qk.session.all() }),
        client.invalidateQueries({ queryKey: qk.people.all() }),
      ]),
  });
}
