import { Stack } from '@mantine/core';
import { useState } from 'react';
import { Button, PopOut, Text } from '@/shared/ds';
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
  // What was done when the list opened folds away; a row ticked while it is
  // open stays where it is, struck through, until the next time it opens. The
  // rows may arrive after it opens, so what counts is whether a row was seen
  // not done during this visit.
  const notDoneNow = groups.flatMap((group) =>
    group.rows.filter((row) => !row.isDone).map((row) => row.id),
  );
  const [visit, setVisit] = useState(() => ({ opened, seen: new Set(notDoneNow) }));
  if (visit.opened !== opened) setVisit({ opened, seen: new Set(notDoneNow) });
  else if (notDoneNow.some((id) => !visit.seen.has(id))) {
    setVisit({ opened, seen: new Set([...visit.seen, ...notDoneNow]) });
  }
  const isFolded = (row: { id: string; isDone: boolean }) => row.isDone && !visit.seen.has(row.id);
  const color = useFamily().people.find((each) => each.id === person.id)?.color;
  const counted = groups.filter((group) => group.isCounted).flatMap((group) => group.rows);
  const done = groups.flatMap((group) => group.rows.filter((row) => isFolded(row)));
  const shown = groups
    .map((group) => ({ ...group, rows: group.rows.filter((row) => !isFolded(row)) }))
    .filter((group) => group.rows.length > 0);
  const title = `${person.name}'s day`;
  return (
    <PopOut
      isOpen={opened}
      onClose={onClose}
      title={title}
      person={
        color
          ? {
              name: person.name,
              color,
              left: person.left,
              total: Math.max(counted.length, person.left),
            }
          : undefined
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
    </PopOut>
  );
}
