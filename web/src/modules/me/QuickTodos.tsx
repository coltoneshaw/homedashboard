import { Stack } from '@mantine/core';
import { Text, TickRow, Tile } from '@/shared/ds';
import type { TodoRow } from './api/todoRows';

interface QuickTodosProperties {
  todos: readonly TodoRow[];
  /**
  How many are left today: the server's number for this person.
  */
  left: number;
  onToggle: (id: string, isDone: boolean) => void;
}

/**
A grown-up's own list for today: tick things off.
*/
export function QuickTodos({ todos, left, onToggle }: QuickTodosProperties) {
  return (
    <Tile label="Quick to-dos" hint={left === 0 ? 'All done' : `${left} to go`}>
      {todos.length === 0 ? <Text tone="quiet">Nothing to do today</Text> : null}
      <Stack gap="xs">
        {todos.map((todo) => (
          <TickRow
            key={todo.id}
            label={todo.title}
            isDone={todo.isDone}
            onChange={(isDone) => {
              onToggle(todo.id, isDone);
            }}
          />
        ))}
      </Stack>
    </Tile>
  );
}
