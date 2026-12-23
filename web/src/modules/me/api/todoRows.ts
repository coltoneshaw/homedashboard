import type { Todo } from '@/lib/wire';

/**
One line on a card or a list: a to-do named by its source and its own id.
*/
export interface TodoRow {
  id: string;
  title: string;
  isDone: boolean;
  /**
  False for a row due later: listed, but not counted as left.
  */
  isDue: boolean;
}

/**
The key of a row on a screen: its source, its id and whose list it is on. A shared goal number is one item with one id on each owner's list, so the person is part of the key; rows are never merged by id.
*/
export function todoKey(todo: Pick<Todo, 'source' | 'id' | 'personId'>): string {
  return `${todo.source}:${todo.id}:${String(todo.personId)}`;
}

/**
Whether a to-do is for today: due today or overdue. The server counts what is left the same way, for a card and for the face in the dock, so a card lists only these and the two numbers are one.
*/
export function isForToday(todo: Pick<Todo, 'due'>): boolean {
  return todo.due === 'today' || todo.due === 'late';
}

/**
The lines a card draws, in the order the server sent them. A row due later is listed, and left out of what is counted as left, as the server counts it.
*/
export function todoRows(items: readonly Todo[]): readonly TodoRow[] {
  return items.map((todo) => ({
    id: todoKey(todo),
    title: todo.title,
    isDone: todo.done,
    isDue: isForToday(todo),
  }));
}
