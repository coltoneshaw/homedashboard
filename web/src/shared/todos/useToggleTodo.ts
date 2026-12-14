import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiJson, withQuery } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Todo, TodoResult } from '@/lib/wire';

/**
The area each kind of todo belongs to, whose own screens also change.
*/
const SOURCE_ROOTS = { chore: 'chores', task: 'tasks', mealPrep: 'meals', goal: 'goals' } as const;

interface ToggleOptions {
  /**
  Ticks for another day, `YYYY-MM-DD`. Parents only: the wall may tick for
  today and nothing else.
  */
  date?: string | undefined;
}

/**
Ticks or un-ticks a todo, whichever feature it comes from. A tick may earn
stars and an un-tick may take them back, so the bank, the counts and every
assembled screen are asked for again. The server may refuse an un-tick with a
409 and a sentence to show.
*/
export function useToggleTodo({ date }: ToggleOptions = {}) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ todo, done }: { todo: Todo; done: boolean }) =>
      apiJson<TodoResult>(
        done ? 'PUT' : 'DELETE',
        withQuery(`/todos/${todo.source}/${todo.id}/done`, { date }),
      ),
    onSuccess: (_result, { todo }) => {
      const roots = [
        qk.todos,
        qk.stars,
        qk[SOURCE_ROOTS[todo.source]],
        qk.today,
        qk.dashboard,
        qk.reset,
        qk.people,
      ];
      for (const root of roots) void client.invalidateQueries({ queryKey: root.all() });
    },
  });
}
