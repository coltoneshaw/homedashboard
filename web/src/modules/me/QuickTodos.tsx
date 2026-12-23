import { ScrollArea } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text, Tile } from '@/shared/ds';
import type { TodoRow } from './api/todoRows';
import { TodoRows } from './tasks/TodoRows';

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
  The Add field under the list, when whoever is here may add.
  */
  add?: ReactNode;
}

/**
A person's own list for today: tick things off, open a task to change it, and
add one.
*/
export function QuickTodos({ todos, left, onToggle, onEdit, add }: QuickTodosProperties) {
  return (
    <Tile label="Quick to-dos" hint={left === 0 ? 'All done' : `${left} to go`}>
      {todos.length === 0 ? <Text tone="quiet">Nothing to do today</Text> : null}
      {/* The rows scroll inside a tile with no room left; the Add field stays in view under them. */}
      <ScrollArea flex={1} mih={0} type="auto" offsetScrollbars>
        <TodoRows todos={todos} onToggle={onToggle} onEdit={onEdit} />
      </ScrollArea>
      {add}
    </Tile>
  );
}
