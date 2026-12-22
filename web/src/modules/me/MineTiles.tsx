import { useFamily, useFrame, useNow } from '@/shared/board';
import { sampleWeekFor } from '@/shared/sample/sampleWeek';
import { samplePersonDaysFor } from './meFixtures';
import { MyDay, WhatsNext } from './MyDay';
import { QuickTodos } from './QuickTodos';
import { useTodos } from './todosStore';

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

/**
A person's own short list, on their own board.
*/
export function QuickTodosTile() {
  const mine = useMine();
  const { todos, toggle, add } = useTodos();
  if (!mine) return null;
  return (
    <QuickTodos
      todos={todos[mine.person.id] ?? []}
      onToggle={toggle}
      onAdd={(title) => {
        add(mine.person.id, title);
      }}
    />
  );
}
