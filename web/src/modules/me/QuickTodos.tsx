import type { ReactNode } from 'react';
import { FitList, Text, Tile } from '@/shared/ds';
import type { TodoRow } from './api/todoRows';
import { TodoLine } from './tasks/TodoRows';

interface QuickTodosProperties {
  todos: readonly TodoRow[];
  /**
  How many are left today: the server's number for this person.
  */
  left: number;
  onToggle: (id: string, isDone: boolean) => void;
  /**
  Opens a task to change it. Left out, no row opens.
  */
  onEdit?: (taskId: number) => void;
  /**
  Opens every row. "+N more" is a button with it.
  */
  onMore?: () => void;
  /**
  The Add field under the list, when whoever is here may add.
  */
  add?: ReactNode;
}

/**
A person's own list for today: tick things off, open a task to change it, and
add one. The rows that fit whole, then "+N more"; the Add field always shows
under them.
*/
export function QuickTodos({ todos, left, onToggle, onEdit, onMore, add }: QuickTodosProperties) {
  return (
    <Tile
      label="Quick to-dos"
      hint={left === 0 ? 'All done' : `${String(left)} of ${String(todos.length)} to go`}
    >
      {todos.length === 0 ? <Text tone="quiet">Nothing to do today</Text> : null}
      <FitList
        label="Quick to-dos"
        noun="to-dos"
        items={todos}
        keyOf={(todo) => todo.id}
        {...(onMore ? { onMore } : {})}
      >
        {(todo) => <TodoLine todo={todo} onToggle={onToggle} onEdit={onEdit} />}
      </FitList>
      {add}
    </Tile>
  );
}
