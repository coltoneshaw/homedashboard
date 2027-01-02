import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type {
  PeopleContactChange,
  PeopleDetailsInput,
  PeopleTouchInput,
  PeopleContactInput,
  PeopleDateInput,
} from '@/lib/wire';

const keys = keysFor('contacts');

/**
The people in the family's life beyond the house, soonest date first, as this
reader may see them.
*/
export function usePeople() {
  return useQuery({
    queryKey: keys.list(),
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
  return useChange('PATCH /contacts/{id}', (given: { id: number; body: PeopleContactChange }) => ({
    path: { id: given.id },
    body: given.body,
  }));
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

/**
One person with everything this reader may see: a parent signed in as a person
also gets their details.
*/
export function usePerson(id: number) {
  return useQuery({
    queryKey: keys.detail(id),
    queryFn: () => api('GET /contacts/{id}', { path: { id } }),
  });
}

/**
Saves a person's private part (phone, email, address, notes) in one go.
*/
export function useSaveDetails() {
  return useChange(
    'PUT /contacts/{id}/details',
    (given: { id: number; body: PeopleDetailsInput }) => ({
      path: { id: given.id },
      body: given.body,
    }),
  );
}

/**
Logs a call or a visit, today unless a day is given.
*/
export function useLogTouch() {
  return useChange(
    'POST /contacts/{id}/touches',
    (given: { id: number; body: PeopleTouchInput }) => ({
      path: { id: given.id },
      body: given.body,
    }),
  );
}

/**
A person's gift ideas: the list under them, read as the lists module reads it
so a tick anywhere shows here.
*/
export function useGifts(listId: number | undefined) {
  return useQuery({
    queryKey: keysFor('lists').detail(listId ?? 0),
    queryFn: () => api('GET /lists/{id}', { path: { id: listId ?? 0 } }),
    enabled: listId !== undefined,
  });
}

/**
Adds a gift idea; the first one makes the list.
*/
export function useAddGift() {
  return useChange('POST /contacts/{id}/gifts', (given: { id: number; name: string }) => ({
    path: { id: given.id },
    body: { name: given.name },
  }));
}

/**
Marks a gift idea given.
*/
export function useGiveGift(listId: number) {
  return useChange('PUT /lists/{id}/items/{itemId}/done', (itemId: number) => ({
    path: { id: listId, itemId },
  }));
}

/**
Puts a given gift idea back.
*/
export function useUngiveGift(listId: number) {
  return useChange('DELETE /lists/{id}/items/{itemId}/done', (itemId: number) => ({
    path: { id: listId, itemId },
  }));
}

/**
Takes a gift idea off the list.
*/
export function useRemoveGift(listId: number) {
  return useChange('DELETE /lists/{id}/items/{itemId}', (itemId: number) => ({
    path: { id: listId, itemId },
  }));
}
