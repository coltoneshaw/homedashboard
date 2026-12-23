import { Box, Group, ScrollArea, Stack } from '@mantine/core';
import { IconPencil } from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { IconButton, Text, TickRow, Tile } from '@/shared/ds';
import type { TodoRow } from './api/todoRows';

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
        <Stack gap="xs">
          {todos.map((todo) => {
            const row = (
              <TickRow
                label={todo.title}
                isDone={todo.isDone}
                onChange={(isDone) => {
                  onToggle(todo.id, isDone);
                }}
              />
            );
            const { taskId } = todo;
            if (!onEdit || taskId === undefined) return <Box key={todo.id}>{row}</Box>;
            return (
              <Group key={todo.id} gap="xs" wrap="nowrap">
                <Box flex={1} miw={0}>
                  {row}
                </Box>
                <IconButton
                  label={`Edit ${todo.title}`}
                  icon={IconPencil}
                  kind="soft"
                  isTouchSized
                  onClick={() => {
                    onEdit(taskId);
                  }}
                />
              </Group>
            );
          })}
        </Stack>
      </ScrollArea>
      {add}
    </Tile>
  );
}
