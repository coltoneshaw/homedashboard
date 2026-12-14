import { useQuery } from '@tanstack/react-query';
import { apiJson, withQuery } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Todo, TodoList } from '@/lib/wire';

interface TodoFilter {
  /**
  `YYYY-MM-DD`; today when left out.
  */
  date?: string | undefined;
  personId?: number | undefined;
  source?: Todo['source'] | undefined;
}

/**
The one todo list, across chores, tasks, meal prep and goals, in the server's
order. Filter by date, person or source.
*/
export function useTodos(filter: TodoFilter = {}) {
  const parameters: Record<string, string | number> = {};
  if (filter.date !== undefined) parameters['date'] = filter.date;
  if (filter.personId !== undefined) parameters['personId'] = filter.personId;
  if (filter.source !== undefined) parameters['source'] = filter.source;
  return useQuery({
    queryKey: qk.todos.list(parameters),
    queryFn: () => apiJson<TodoList>('GET', withQuery('/todos', parameters)),
  });
}
