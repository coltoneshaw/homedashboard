import { useState } from 'react';
import { OffBoard, useFamily, useFrame, useNow } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import type { Todo } from '@/lib/wire';
import { sampleWeekFor } from '@/shared/sample/sampleWeek';
import { samplePersonDaysFor } from './meFixtures';
import { MyDay, WhatsNext } from './MyDay';
import { QuickTodos } from './QuickTodos';
import { todoRows } from './api/todoRows';
import { useTodoList } from './api/useTodoList';
import { useTodoToggle } from './api/useTodoToggle';
import { useCanChangeTasks } from './api/useCanChangeTasks';
import { AddTask } from './tasks/AddTask';
import { TaskDialog } from './tasks/TaskDialog';
import { WholeList } from './tasks/WholeList';

/**
The person a board is for and their day, or nothing on a board that is nobody's.
*/
function useMine() {
  const personId = useFrame()?.personId;
  const person = useFamily().people.find((candidate) => candidate.id === personId);
  const now = useNow();
  const tonight = sampleWeekFor(now.today).find((slot) => slot.isToday);
  const dinner = tonight && 'dinner' in tonight ? tonight.dinner.title : undefined;
  const day = samplePersonDaysFor(dinner).find((candidate) => candidate.id === personId);
  return person && day ? { person, day, now } : undefined;
}

/**
One person's events today, on their own board. A kid gets bigger rows.
*/
export function MyDayTile() {
  const mine = useMine();
  if (!mine) return null;
  return (
    <MyDay
      events={mine.day.events}
      now={mine.now.minutes}
      date={mine.now.date}
      isBig={mine.person.isKid}
    />
  );
}

/**
The very next thing in a person's day, in the biggest type on the screen.
*/
export function WhatsNextTile() {
  const mine = useMine();
  return mine ? <WhatsNext events={mine.day.events} now={mine.now.minutes} /> : null;
}

function TodoList({
  items,
  person,
}: {
  items: readonly Todo[];
  person: { id: number; name: string; left: number };
}) {
  const { toggle, dialogs } = useTodoToggle(items, person.id);
  const canChange = useCanChangeTasks(person.id);
  const [editing, setEditing] = useState<number>();
  const [isOpen, setIsOpen] = useState(false);
  const todos = todoRows(items);
  return (
    <>
      <QuickTodos
        todos={todos}
        left={person.left}
        onToggle={toggle}
        onMore={() => {
          setIsOpen(true);
        }}
        {...(canChange && {
          onEdit: setEditing,
          add: <AddTask personId={person.id} />,
        })}
      />
      {dialogs}
      <OffBoard>
        <WholeList
          person={person}
          todos={todos}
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
A person's own list for today, on their own board. Whoever may add to it
(the person, or a parent) gets the Add field and opens a task to change it.
*/
export function QuickTodosTile() {
  const mine = useMine();
  const list = useTodoList(mine?.person.id);
  if (!mine) return null;
  return (
    <QueryState query={list} errorTitle="Could not load to-dos">
      {({ items }) => <TodoList items={items} person={mine.person} />}
    </QueryState>
  );
}

/**
The list with made-up to-dos, for the gallery.
*/
export function QuickTodosPreview() {
  return (
    <QuickTodos
      todos={[
        { id: 'a', title: 'Call the dentist', isDone: false },
        { id: 'b', title: 'Sign the school forms', isDone: true },
      ]}
      left={1}
      onToggle={() => {
        // The gallery's list is not for ticking.
      }}
    />
  );
}
