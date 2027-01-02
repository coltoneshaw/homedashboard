import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { PeopleContactChange, PeopleContactInput, PeopleDateInput } from '@/lib/wire';

const keys = keysFor('people');

/**
The people in the family's life beyond the house, soonest date first, as this
reader may see them.
*/
export function usePeople() {
  return useQuery({
    queryKey: keys.list({ all: true }),
    queryFn: () => api('GET /people/contacts'),
    select: (answer) => answer.contacts,
  });
}

/**
Adds a person with their dates.
*/
export function useAddPerson() {
  return useChange('POST /people/contacts', (body: PeopleContactInput) => ({ body }));
}

/**
Changes a person's name, line or who sees them.
*/
export function useChangePerson() {
  return useChange(
    'PATCH /people/contacts/{id}',
    (given: { id: string; body: PeopleContactChange }) => ({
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
    'PUT /people/contacts/{id}/dates',
    (given: { id: string; dates: PeopleDateInput[] }) => ({
      path: { id: given.id },
      body: { dates: given.dates },
    }),
  );
}
