import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PersonDetailList } from '@/lib/wire';

/**
Everyone, inactive people included, with what only a parent may see
(birthday, sign-in). Parents only: anyone else gets a 403.
*/
export function usePeopleDetails() {
  return useQuery({
    queryKey: qk.people.sub('details'),
    queryFn: () => apiJson<PersonDetailList>('GET', '/people/details'),
    select: (list) => list.people,
  });
}
