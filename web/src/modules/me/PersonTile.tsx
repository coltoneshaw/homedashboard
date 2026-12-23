import { useState } from 'react';
import { Stack } from '@mantine/core';
import { OffBoard, useFamily } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import type { Todo } from '@/lib/wire';
import type { WidgetProperties } from '@/shared/board';
import { Dialog, PersonCard, personColours, Segments, Text } from '@/shared/ds';
import { sampleCards } from './cardFixtures';
import { todoRows } from './api/todoRows';
import { useTodoList } from './api/useTodoList';
import { useTodoToggle } from './api/useTodoToggle';
import { useCanChangeTasks } from './api/useCanChangeTasks';
import { AddTask } from './tasks/AddTask';
import { TaskDialog } from './tasks/TaskDialog';
import { TodoRows } from './tasks/TodoRows';

function noop() {
  // The gallery's card is not for ticking.
}

/**
How many tasks a person's card lists; the rest are behind their name.
*/
const cardLimit = 3;

interface CardProperties {
  person: { id: number; name: string; color: string; left: number };
  card: (typeof sampleCards)[number];
  items: readonly Todo[];
}

function Card({ person, card, items }: CardProperties) {
  const { toggle, dialogs } = useTodoToggle(items, person.id);
  const [isOpen, setIsOpen] = useState(false);
  const canChange = useCanChangeTasks(person.id);
  const [editing, setEditing] = useState<number>();
  const mine = todoRows(items);
  return (
    <>
      {dialogs}
      <PersonCard
        name={person.name}
        color={person.color}
        todos={mine}
        onToggle={toggle}
        limit={cardLimit}
        left={person.left}
        empty="Nothing to do today"
        onOpen={() => {
          setIsOpen(true);
        }}
        goal={card.goal.text}
        goalDrawing={
          <Segments
            total={card.goal.total}
            filled={card.goal.filled}
            label={card.goal.text}
            size="sm"
          />
        }
      />
      <OffBoard>
        <Dialog
          opened={isOpen}
          onClose={() => {
            setIsOpen(false);
          }}
          title={`Everything for ${person.name} today`}
          size="lg"
          centered
        >
          <Stack gap="md">
            <Text tone="quiet">{person.left === 0 ? 'All done' : `${person.left} left`}</Text>
            {mine.length === 0 ? <Text tone="quiet">Nothing to do today</Text> : null}
            <TodoRows todos={mine} onToggle={toggle} onEdit={canChange ? setEditing : undefined} />
            {canChange ? <AddTask personId={person.id} /> : null}
          </Stack>
        </Dialog>
        <TaskDialog
          personId={person.id}
          // Whoever opened it left: it closes with them.
          taskId={canChange ? editing : undefined}
          onClose={() => {
            setEditing(undefined);
          }}
        />
      </OffBoard>
    </>
  );
}

/**
One person's card on a board, in their color: what is left for them today
and one goal. Their name opens the whole list. The list is the server's; the
goal line is still sample content. Whoever may add to their list (they, or
a parent) adds from the whole list, and opens a task there to change it.
*/
export function PersonTile({ settings }: WidgetProperties<{ personId: number }>) {
  const list = useTodoList(settings.personId);
  const person = useFamily().people.find((candidate) => candidate.id === settings.personId);
  const card = sampleCards.find((candidate) => candidate.id === settings.personId);
  if (!person || !card) return null;
  return (
    <QueryState query={list} errorTitle="Could not load to-dos">
      {({ items }) => <Card person={person} card={card} items={items} />}
    </QueryState>
  );
}

const madeTodos = [
  { id: 'a', title: 'Make my bed', isDone: true },
  { id: 'b', title: 'Set the table', isDone: false },
  { id: 'c', title: 'Read for 20 minutes', isDone: false },
];

/**
The card with made-up to-dos, for the gallery.
*/
export function PersonPreview() {
  return <PersonCard name="Fi" color={personColours[2].value} todos={madeTodos} onToggle={noop} />;
}
