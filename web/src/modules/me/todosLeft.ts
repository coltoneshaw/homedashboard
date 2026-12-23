import { useTodoList } from './api/useTodoList';

/**
How many things each person still has to do today, for their face in the dock.
*/
export function useTodosLeft(): Readonly<Record<number, number>> {
  const items = useTodoList().data?.items ?? [];
  const left: Record<number, number> = {};
  for (const todo of items) {
    if (!todo.done) left[todo.personId] = (left[todo.personId] ?? 0) + 1;
  }
  return left;
}
