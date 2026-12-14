import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PersonList } from '@/lib/wire';

/**
The active people in sort order, as every screen may see them: name, initial,
colour, role and how many things each has left today.
*/
export function usePeople() {
  return useQuery({
    queryKey: qk.people.list(),
    queryFn: () => apiJson<PersonList>('GET', '/people'),
    select: (list) => list.people,
  });
}
