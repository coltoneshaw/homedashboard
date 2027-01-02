import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';

const projects = keysFor('projects');

/**
The contacts a parent may pick as guests: the People list as the server sends
it to this reader, read through the route so projects never import People.
*/
export function useGuestChoices() {
  return useQuery({
    queryKey: projects.sub('contacts'),
    queryFn: async () => {
      const { contacts } = await api('GET /contacts');
      return contacts.map((contact) => ({ id: contact.id, name: contact.name }));
    },
    retry: false,
  });
}

/**
Adds a contact to a project as a guest. Parents only. A project that is over
answers 409 with its reason.
*/
export function useAddGuest() {
  return useChange('POST /projects/{id}/guests', (given: { id: number; contactId: number }) => ({
    path: { id: given.id },
    body: { contactId: given.contactId },
  }));
}

/**
Takes a guest off a project. The contact is not touched.
*/
export function useRemoveGuest() {
  return useChange(
    'DELETE /projects/{id}/guests/{contactId}',
    (given: { id: number; contactId: number }) => ({
      path: { id: given.id, contactId: given.contactId },
    }),
  );
}
