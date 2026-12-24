import type { ReactNode } from 'react';
import type { Todo } from '@/lib/wire';

/**
One line on a card or a list: a to-do named by its source and its own id.
*/
export interface TodoRow {
  id: string;
  title: string;
  isDone: boolean;
  /**
  The task's own id, on a row that is a task: it can be opened to change it.
  */
  taskId?: number;
  /**
  A second line: where it came from and when.
  */
  detail?: string;
  /**
  The second line is about something late.
  */
  isDetailUrgent?: boolean;
  /**
  Something at the far end of the row: the mark of its source and who gave it.
  */
  aside?: ReactNode;
}

/**
The key of a row on a screen: its source, its id and whose list it is on. A shared goal number is one item with one id on each owner's list, so the person is part of the key; rows are never merged by id.
*/
export function todoKey(todo: Pick<Todo, 'source' | 'id' | 'personId'>): string {
  return `${todo.source}:${todo.id}:${String(todo.personId)}`;
}

/**
The lines a card draws, in the order the server sent them. How many are left is the server's number (`person.left`), not counted here.
*/
export function todoRows(items: readonly Todo[]): readonly TodoRow[] {
  return items.map((todo) => ({
    id: todoKey(todo),
    title: todo.title,
    isDone: todo.done,
    ...(todo.source === 'task' && { taskId: Number(todo.id) }),
  }));
}
