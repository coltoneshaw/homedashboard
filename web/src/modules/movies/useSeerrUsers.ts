import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';

const keys = keysFor('movies');

/**
Seerr's users by name, each with the person a parent mapped it to. A 409 means
Seerr is not connected, so it is not tried again.
*/
export function useSeerrUsers() {
  return useQuery({
    queryKey: keys.list({ of: 'seerr-users' }),
    queryFn: () => api('GET /movies/seerr-users'),
    select: (answer) => answer.users,
    retry: false,
  });
}

/**
Sets the person a Seerr user is, or clears it with null. The users are read
again once the server has answered, so a refusal puts the picker back.
*/
export function useMapSeerrUser() {
  return useChange(
    'PUT /movies/seerr-users/{id}',
    ({ id, personId }: { id: number; personId: number | null }) => ({
      path: { id },
      body: { personId },
    }),
  );
}
