import { Box, Group, Stack } from '@mantine/core';
import { IconPencil } from '@tabler/icons-react';
import { IconButton, TickRow } from '@/shared/ds';
import type { TodoRow } from '../api/todoRows';

interface TodoRowsProperties {
  todos: readonly TodoRow[];
  onToggle: (id: string, isDone: boolean) => void;
  /**
  Opens a task to change it. Left out, no row opens.
  */
  onEdit?: ((taskId: number) => void) | undefined;
}

/**
One person's rows, every one of them: tick a row, and open a task beside it.
*/
export function TodoRows({ todos, onToggle, onEdit }: TodoRowsProperties) {
  return (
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
  );
}
