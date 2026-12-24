import { useState } from 'react';
import { Stack } from '@mantine/core';
import type { SheetProperties } from '@/shared/board';
import { useFamily, useNow } from '@/shared/board';
import { PersonAvatar, Sheet, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { PersonTodoList, Todo } from '@/lib/wire';
import { useCanChangeTasks } from '../api/useCanChangeTasks';
import { useTodoList } from '../api/useTodoList';
import { useTodoToggle } from '../api/useTodoToggle';
import { AddTask } from '../tasks/AddTask';
import { TaskDialog } from '../tasks/TaskDialog';
import { TodoLine } from '../tasks/TodoRows';
import { groupWord, entriesOf, todosOf } from './entries';
import type { Section } from './entries';
import { NoticeLine } from './NoticeLine';

const ORDER: readonly Section[] = ['overdue', 'today', 'notices', 'comingUp', 'done'];

function Whole({
  list,
  items,
  personId,
}: {
  list: PersonTodoList;
  items: readonly Todo[];
  personId: number;
}) {
  const people = useFamily().people;
  const { toggle, dialogs } = useTodoToggle(todosOf(list, items), personId);
  const canChange = useCanChangeTasks(personId);
  const [editing, setEditing] = useState<number>();
  const { timezone } = useNow();
  const entries = entriesOf(list, items, people, { isFull: true, withComingUp: true, timezone });
  return (
    <Stack gap="lg" maw="calc(var(--mantine-spacing-xl) * 25)" mx="auto" w="100%">
      {canChange ? <AddTask personId={personId} /> : null}
      {list.left === 0 ? <Text tone="quiet">Nothing left today.</Text> : null}
      {ORDER.map((section) => {
        const inSection = entries.filter((entry) => entry.group === section);
        if (inSection.length === 0) return null;
        return (
          <Stack key={section} gap="xs" component="section" aria-label={groupWord(section)}>
            <Title order={2}>{groupWord(section)}</Title>
            {section === 'comingUp' ? <Text tone="quiet">Not counted in what is left</Text> : null}
            {inSection.map((entry) =>
              entry.kind === 'todo' ? (
                <TodoLine
                  key={entry.key}
                  todo={entry.row}
                  onToggle={toggle}
                  onEdit={canChange ? setEditing : undefined}
                />
              ) : (
                <NoticeLine key={entry.key} notice={entry.notice} />
              ),
            )}
          </Stack>
        );
      })}
      {dialogs}
      <TaskDialog
        personId={personId}
        taskId={canChange ? editing : undefined}
        onClose={() => {
          setEditing(undefined);
        }}
      />
    </Stack>
  );
}

/**
Asks the server for the list: mounted only while the sheet is open, so a
closed sheet asks for nothing.
*/
function Loaded({ personId }: { personId: number }) {
  const query = useTodoList(personId);
  return (
    <QueryState query={query} errorTitle="Could not load to-dos">
      {({ list, items }) => (list ? <Whole list={list} items={items} personId={personId} /> : null)}
    </QueryState>
  );
}

/**
One person's whole list, full screen: everything in their number, grouped as
the server sent it, then what is coming up, which is not in the number. The
subject is the person's id. It asks the server when it opens.
*/
export function TodoSheetView({ subject, onClose }: SheetProperties) {
  const personId = subject === undefined ? undefined : Number(subject);
  const person = useFamily().people.find((each) => each.id === personId);
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title={person ? `${person.name}'s to do` : 'To do'}
      {...(person && { lead: <PersonAvatar name={person.name} color={person.color} size="lg" /> })}
    >
      {personId === undefined ? null : <Loaded personId={personId} />}
    </Sheet>
  );
}
