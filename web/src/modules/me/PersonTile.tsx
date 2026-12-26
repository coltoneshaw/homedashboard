import { useState } from 'react';
import { useNavigate } from 'react-router';
import { OffBoard, useFamily, useOpenSheet } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import type { Todo } from '@/lib/wire';
import type { WidgetProperties } from '@/shared/board';
import { Button, Notice, PersonCard, personColours } from '@/shared/ds';
import { todoRows } from './api/todoRows';
import { useTodoList } from './api/useTodoList';
import { useTodoToggle } from './api/useTodoToggle';
import { useCanAddTask, useCanChangeTasks } from './api/useCanChangeTasks';
import { ADD_TASK_SHEET } from './todo/ids';
import { TaskDialog } from './tasks/TaskDialog';
import { WholeList } from './tasks/WholeList';
import type { ListGroup } from './tasks/WholeList';

function noop() {
  // The gallery's card is not for ticking.
}

const GROUPS = [
  { due: 'late', title: 'Overdue', isCounted: true },
  { due: 'today', title: 'Today', isCounted: true },
  { due: 'later', title: 'This week', isCounted: false },
  { due: 'month', title: 'This month', isCounted: false },
] as const;

/**
The server's rows under when they are due. Nothing is counted here: what is
left is the server's number.
*/
function groupsOf(items: readonly Todo[]): ListGroup[] {
  return GROUPS.map(({ due, title, isCounted }) => ({
    key: due,
    title,
    isCounted,
    rows: todoRows(items.filter((todo) => todo.due === due)),
  })).filter((group) => group.rows.length > 0);
}

interface CardProperties {
  person: { id: number; name: string; color: string; left: number };
  items: readonly Todo[];
}

function Card({ person, items }: CardProperties) {
  const { toggle, dialogs } = useTodoToggle(items, person.id);
  const [isOpen, setIsOpen] = useState(false);
  const canChange = useCanChangeTasks(person.id);
  const [editing, setEditing] = useState<number>();
  const mine = todoRows(items);
  const navigate = useNavigate();
  const { open } = useOpenSheet();
  const canAdd = useCanAddTask(person.id);
  return (
    <>
      {dialogs}
      <PersonCard
        name={person.name}
        color={person.color}
        todos={mine}
        onToggle={toggle}
        left={person.left}
        empty="Nothing to do today"
        onOpen={() => {
          setIsOpen(true);
        }}
        onOpenPage={() => {
          void navigate(`/me/${String(person.id)}`);
        }}
        {...(canAdd && {
          onAdd: () => {
            open(ADD_TASK_SHEET, String(person.id));
          },
        })}
      />
      <OffBoard>
        <WholeList
          person={person}
          groups={groupsOf(items)}
          opened={isOpen}
          onClose={() => {
            setIsOpen(false);
          }}
          onToggle={toggle}
          onEdit={canChange ? setEditing : undefined}
        />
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
One person's card on a board, in their color: what is left for them today,
as the server sends it (chores, goal steps, tasks). Their face and name open their page, and "+N more" opens the whole list. Whoever may add to their list (they, or
a parent) adds from the whole list, and opens a task there to change it.
*/
export function PersonTile({ settings }: WidgetProperties<{ personId: number }>) {
  const list = useTodoList(settings.personId);
  const family = useFamily();
  const person = family.people.find((candidate) => candidate.id === settings.personId);
  // Until the server has named the family the tile holds its place.
  if (family.status === 'loading') {
    return (
      <Notice
        kind="waiting"
        title="Loading the family"
        action={<Button onClick={family.retry}>Try again</Button>}
      />
    );
  }
  // The list on its way: the same waiting frame every other tile draws, never an empty place.
  if (list.isPending) return <Notice kind="waiting" title="Loading" />;
  // Someone the server does not list has no card (a family that failed shows the screen's own words).
  if (!person) return null;
  return (
    <QueryState query={list} errorTitle="Could not load to-dos">
      {({ items }) => <Card person={person} items={items} />}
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
