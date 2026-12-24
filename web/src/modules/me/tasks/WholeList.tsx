import { Stack } from '@mantine/core';
import { Dialog, Text, Title } from '@/shared/ds';
import type { TodoRow } from '../api/todoRows';
import { AddTask } from './AddTask';
import { TodoRows } from './TodoRows';

/**
A run of rows under one word. What is not counted says so.
*/
export interface ListGroup {
  key: string;
  title: string;
  isCounted: boolean;
  rows: readonly TodoRow[];
}

interface WholeListProperties {
  person: { id: number; name: string; left: number };
  /**
  Overdue and today count toward what is left; this week and this month do not.
  */
  groups: readonly ListGroup[];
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
Everything on a person's list, every row, grouped by when it is due, with the Add field for
whoever may add. What "+N more" and their name open.
*/
export function WholeList({
  person,
  groups,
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
        <Text tone="quiet">{person.left === 0 ? 'All done' : `${person.left} left today`}</Text>
        {groups.length === 0 ? <Text tone="quiet">Nothing to do today</Text> : null}
        {groups.map((group) => (
          <Stack key={group.key} gap="xs" component="section" aria-label={group.title}>
            <Title order={2}>{group.title}</Title>
            {group.isCounted ? null : <Text tone="quiet">Not counted in what is left</Text>}
            <TodoRows todos={group.rows} onToggle={onToggle} onEdit={onEdit} />
          </Stack>
        ))}
        {onEdit ? <AddTask personId={person.id} /> : null}
      </Stack>
    </Dialog>
  );
}
