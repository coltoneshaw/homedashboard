import { Box, Group } from '@mantine/core';
import type { PersonTodoList, Todo, TodoNotice } from '@/lib/wire';
import { weekdayShortDay } from '@/lib/dates';
import type { FamilyPerson } from '@/shared/board';
import { Icon, PersonAvatar } from '@/shared/ds';
import { todoKey } from '../api/todoRows';
import type { TodoRow } from '../api/todoRows';
import { timeOf } from '../log/days';
import { sourceOf } from './sources';

/**
The groups of a person's list, in the order they are drawn. Coming up is not
counted in the number.
*/
export type Section = 'overdue' | 'today' | 'notices' | 'comingUp' | 'done';

/**
One line of the list: a to-do the server sent, or a notice.
*/
export type Entry =
  | { kind: 'todo'; key: string; group: Section; row: TodoRow }
  | { kind: 'notice'; key: string; group: 'notices'; notice: TodoNotice };

const WORDS: Record<Section, string> = {
  overdue: 'Overdue',
  today: 'Today',
  notices: 'Notices',
  comingUp: 'Coming up',
  done: 'Done',
};

/**
What a group is called.
*/
export function groupWord(group: Section): string {
  return WORDS[group];
}

function whenOf(todo: Todo, group: Section): string {
  if (group === 'overdue')
    return todo.dueOn ? `Overdue since ${weekdayShortDay(todo.dueOn)}` : 'Overdue';
  if (group === 'today') return 'Today';
  if (todo.dueOn) return weekdayShortDay(todo.dueOn);
  return todo.due === 'month' ? 'This month' : 'This week';
}

/**
"Done by Jo, 9:30 AM": who ticked it and when, when someone other than the person did, or the source
recorded a time. Nothing when the server sent neither.
*/
function doneWords(
  todo: Todo,
  people: readonly FamilyPerson[],
  timezone: string | undefined,
): string {
  const by =
    todo.doneBy === undefined || todo.doneBy === todo.personId
      ? undefined
      : people.find((each) => each.id === todo.doneBy);
  const at =
    todo.doneAt !== undefined && timezone !== undefined ? timeOf(todo.doneAt, timezone) : undefined;
  if (by && at) return `Done by ${by.name}, ${at}`;
  if (by) return `Done by ${by.name}`;
  return at ? `Done, ${at}` : 'Done';
}

function rowOf(
  todo: Todo,
  group: Section,
  people: readonly FamilyPerson[],
  isFull: boolean,
  timezone: string | undefined,
): TodoRow {
  const giver = todo.givenBy === undefined ? undefined : people.find((p) => p.id === todo.givenBy);
  const source = sourceOf[todo.source];
  const when =
    group === 'done' ? doneWords(todo, people, isFull ? timezone : undefined) : whenOf(todo, group);
  const words = [source.word, isFull ? when : groupWord(group)];
  if (isFull && giver) words.push(`from ${giver.name}`);
  return {
    id: todoKey(todo),
    title: todo.title,
    isDone: todo.done,
    detail: words.join(' · '),
    ...(group === 'overdue' && { isDetailUrgent: true }),
    ...(todo.source === 'task' && { taskId: Number(todo.id) }),
    aside: (
      <Group gap="xs" wrap="nowrap">
        {giver ? (
          <Box role="img" aria-label={`from ${giver.name}`}>
            <PersonAvatar name={giver.name} color={giver.color} size="sm" />
          </Box>
        ) : null}
        <Icon of={source.icon} size="sm" tone="quiet" />
      </Group>
    ),
  };
}

/**
The lines of a person's list, as the server grouped them: overdue, today,
then notices, then (when asked for) what is coming up, then what is done today
(from `items`, outside the number). Nothing is counted
here: how many are left is `list.left`.
*/
export function entriesOf(
  list: PersonTodoList,
  items: readonly Todo[],
  people: readonly FamilyPerson[],
  options: { isFull: boolean; withComingUp: boolean; timezone?: string },
): Entry[] {
  const todos = (items: readonly Todo[], group: Section): Entry[] =>
    items.map((todo) => ({
      kind: 'todo',
      key: todoKey(todo),
      group,
      row: rowOf(todo, group, people, options.isFull, options.timezone),
    }));
  return [
    ...todos(list.overdue, 'overdue'),
    ...todos(list.today, 'today'),
    ...list.notices.map((notice): Entry => ({
      kind: 'notice',
      key: `notice:${String(notice.id)}`,
      group: 'notices',
      notice,
    })),
    ...(options.withComingUp ? todos(list.comingUp, 'comingUp') : []),
    ...todos(
      items.filter((todo) => todo.done),
      'done',
    ),
  ];
}

/**
Every to-do a list holds, for ticking.
*/
export function todosOf(list: PersonTodoList, items: readonly Todo[]): readonly Todo[] {
  return [...list.overdue, ...list.today, ...list.comingUp, ...items.filter((todo) => todo.done)];
}
