import { Box, Group, Stack } from '@mantine/core';
import { IconPencil } from '@tabler/icons-react';
import { IconButton, TickRow } from '@/shared/ds';
import type { TodoRow } from '../api/todoRows';

interface TodoLineProperties {
  todo: TodoRow;
  onToggle: (id: string, isDone: boolean) => void;
  /**
  Opens a task to change it. Left out, no row opens.
  */
  onEdit?: ((taskId: number) => void) | undefined;
}

/**
One row: its tick, and the pencil that opens its task when it is one.
*/
export function TodoLine({ todo, onToggle, onEdit }: TodoLineProperties) {
  const row = (
    <TickRow
      label={todo.title}
      isDone={todo.isDone}
      {...(todo.detail !== undefined && { detail: todo.detail })}
      {...(todo.isDetailUrgent && { isDetailUrgent: true })}
      {...(todo.aside !== undefined && { aside: todo.aside })}
      onChange={(isDone) => {
        onToggle(todo.id, isDone);
      }}
    />
  );
  const { taskId } = todo;
  if (!onEdit || taskId === undefined) return row;
  return (
    <Group gap="xs" wrap="nowrap">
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
}

interface TodoRowsProperties extends Omit<TodoLineProperties, 'todo'> {
  todos: readonly TodoRow[];
}

/**
One person's rows, every one of them: tick a row, and open a task beside it.
*/
export function TodoRows({ todos, onToggle, onEdit }: TodoRowsProperties) {
  return (
    <Stack gap="xs">
      {todos.map((todo) => (
        <TodoLine key={todo.id} todo={todo} onToggle={onToggle} onEdit={onEdit} />
      ))}
    </Stack>
  );
}
