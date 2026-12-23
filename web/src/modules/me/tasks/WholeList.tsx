import { Stack } from '@mantine/core';
import { Dialog, Text } from '@/shared/ds';
import type { TodoRow } from '../api/todoRows';
import { AddTask } from './AddTask';
import { TodoRows } from './TodoRows';

interface WholeListProperties {
  person: { id: number; name: string; left: number };
  todos: readonly TodoRow[];
  opened: boolean;
  onClose: () => void;
  onToggle: (id: string, isDone: boolean) => void;
  /**
  Opens a task to change it, for whoever may change the list. Left out, no
  row opens and there is no Add field.
  */
  onEdit?: ((taskId: number) => void) | undefined;
}

/**
Everything on a person's list today, every row, with the Add field for
whoever may add. What "+N more" and their name open.
*/
export function WholeList({
  person,
  todos,
  opened,
  onClose,
  onToggle,
  onEdit,
}: WholeListProperties) {
  return (
    <Dialog
      opened={opened}
      onClose={onClose}
      title={`Everything for ${person.name} today`}
      size="lg"
      centered
    >
      <Stack gap="md">
        <Text tone="quiet">{person.left === 0 ? 'All done' : `${person.left} left`}</Text>
        {todos.length === 0 ? <Text tone="quiet">Nothing to do today</Text> : null}
        <TodoRows todos={todos} onToggle={onToggle} onEdit={onEdit} />
        {onEdit ? <AddTask personId={person.id} /> : null}
      </Stack>
    </Dialog>
  );
}
