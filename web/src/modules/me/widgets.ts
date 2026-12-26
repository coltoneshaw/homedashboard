import { defineWidget, noSettings, tileRead, useFamily } from '@/shared/board';
import { MyDayTile, WhatsNextTile } from './MineTiles';
import { TodoPreview, TodoTile } from './todo/TodoTile';
import { todoListQuery } from './api/useTodoList';
import { PersonPreview, PersonTile } from './PersonTile';

const PERSON_TILE = 'me.person';

/**
What the server sends when there is nothing to do.
*/
const noTodos = {
  'GET /todos': () => ({
    date: '2026-12-14',
    items: [],
    list: { left: 0, overdue: [], today: [], notices: [], comingUp: [] },
  }),
};

/**
One card for each person in the family, as the server lists them.
*/
function usePersonChoices() {
  const family = useFamily();
  return family.people.map((person) => ({
    id: `${PERSON_TILE}:${String(person.id)}`,
    label: person.name,
    settings: { personId: person.id },
  }));
}

function parsePerson(raw: unknown): { personId: number } {
  return {
    personId:
      typeof raw === 'object' &&
      raw !== null &&
      'personId' in raw &&
      typeof raw.personId === 'number'
        ? raw.personId
        : -1,
  };
}

export const personWidget = defineWidget({
  id: PERSON_TILE,
  name: "A person's day",
  sizes: ['1x1', '1x2', '2x1'],
  parse: parsePerson,
  useChoices: usePersonChoices,
  isDrawnWhileChoosing: true,
  reads: (settings) => [tileRead(todoListQuery(settings.personId))],
  Component: PersonTile,
  Preview: PersonPreview,
  emptyState: noTodos,
});

export const myDayWidget = defineWidget({
  id: 'me.day',
  name: 'My day',
  sizes: ['2x2', '2x3', '1x2', '1x3', '2x1'],
  isPersonal: true,
  parse: noSettings,
  Component: MyDayTile,
});

export const whatsNextWidget = defineWidget({
  id: 'me.next',
  name: "What's next",
  sizes: ['2x1', '1x1', '2x2'],
  isPersonal: true,
  parse: noSettings,
  Component: WhatsNextTile,
});

/**
What is left for the person whose board this is: the number on their face,
explained. Its sheet is the whole list.
*/
export const todoWidget = defineWidget({
  id: 'me.todos',
  name: 'To do',
  sizes: ['2x1', '2x2', '2x3', '1x2', '1x1'],
  isPersonal: true,
  parse: noSettings,
  Component: TodoTile,
  Preview: TodoPreview,
  emptyState: noTodos,
});
