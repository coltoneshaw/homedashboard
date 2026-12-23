import { isForToday } from './api/todoRows';
import { useTodoList } from './api/useTodoList';

/**
How many things each person still has to do today, for their face in the dock: not done and due today or overdue, as the server counts it.
*/
export function useTodosLeft(): Readonly<Record<number, number>> {
  const items = useTodoList().data?.items ?? [];
  const left: Record<number, number> = {};
  for (const todo of items) {
    if (!todo.done && isForToday(todo)) left[todo.personId] = (left[todo.personId] ?? 0) + 1;
  }
  return left;
}
