import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { PeopleContactChange, PeopleContactInput, PeopleDateInput } from '@/lib/wire';

const keys = keysFor('contacts');

/**
The people in the family's life beyond the house, soonest date first, as this
reader may see them.
*/
export function usePeople() {
  return useQuery({
    queryKey: keys.list({ all: true }),
    queryFn: () => api('GET /contacts'),
    select: (answer) => answer.contacts,
  });
}

/**
Adds a person with their dates.
*/
export function useAddPerson() {
  return useChange('POST /contacts', (body: PeopleContactInput) => ({ body }));
}

/**
Changes a person's name, line or who sees them.
*/
export function useChangePerson() {
  return useChange(
    'PATCH /contacts/{id}',
    (given: { id: number; body: PeopleContactChange }) => ({
      path: { id: given.id },
      body: given.body,
    }),
  );
}

/**
Saves a person's whole list of dates in one go.
*/
export function useSaveDates() {
  return useChange(
    'PUT /contacts/{id}/dates',
    (given: { id: number; dates: PeopleDateInput[] }) => ({
      path: { id: given.id },
      body: { dates: given.dates },
    }),
  );
}
