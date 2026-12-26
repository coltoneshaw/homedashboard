import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

/**
Everything there is to do today, for one person or for everyone. What the server tells `todos` makes it stale.
*/
export function useTodoList(personId?: number) {
  return useQuery(todoListQuery(personId));
}

/**
The read behind `useTodoList`, so a tile can ask for it before it is drawn and the shell can hold it.
*/
export function todoListQuery(personId?: number) {
  return {
    queryKey: qk.todos.list(personId === undefined ? {} : { personId }),
    queryFn: () => api('GET /todos', { query: personId === undefined ? {} : { personId } }),
  };
}
