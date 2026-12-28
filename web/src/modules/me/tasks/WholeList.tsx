import { Stack } from '@mantine/core';
import { useState } from 'react';
import { Button, Dialog, PersonHead, Text } from '@/shared/ds';
import { useFamily } from '@/shared/board';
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
  const [isDoneOpen, setDoneOpen] = useState(false);
  const color = useFamily().people.find((each) => each.id === person.id)?.color;
  const counted = groups.filter((group) => group.isCounted).flatMap((group) => group.rows);
  const done = groups.flatMap((group) => group.rows.filter((row) => row.isDone));
  const shown = groups
    .map((group) => ({ ...group, rows: group.rows.filter((row) => !row.isDone) }))
    .filter((group) => group.rows.length > 0);
  const title = `${person.name}'s day`;
  return (
    <Dialog
      opened={opened}
      onClose={onClose}
      isPopOut
      headColor={color}
      title={
        color ? (
          <PersonHead
            name={person.name}
            color={color}
            title={title}
            left={person.left}
            total={counted.length}
          />
        ) : (
          title
        )
      }
    >
      <Stack gap="lg">
        {groups.length === 0 ? <Text tone="quiet">Nothing to do today</Text> : null}
        {shown.map((group) => (
          <Stack key={group.key} gap="xs" component="section" aria-label={group.title}>
            <Text kind="label">
              {group.isCounted ? group.title : `${group.title}, not counted`}
            </Text>
            <TodoRows todos={group.rows} onToggle={onToggle} onEdit={onEdit} />
          </Stack>
        ))}
        {done.length > 0 ? (
          <Stack gap="xs" component="section" aria-label="Done today">
            <Button
              kind="quiet"
              onClick={() => {
                setDoneOpen(!isDoneOpen);
              }}
            >
              {`Done today (${done.length})`}
            </Button>
            {isDoneOpen ? <TodoRows todos={done} onToggle={onToggle} onEdit={onEdit} /> : null}
          </Stack>
        ) : null}
        {onEdit ? <AddTask personId={person.id} /> : null}
      </Stack>
    </Dialog>
  );
}
