import { defineWidget, noSettings, useFamily } from '@/shared/board';
import { MyDayTile, QuickTodosPreview, QuickTodosTile, WhatsNextTile } from './MineTiles';
import { PersonPreview, PersonTile } from './PersonTile';

const PERSON_TILE = 'me.person';

/**
What the server sends when there is nothing to do.
*/
const noTodos = { 'GET /todos': () => ({ date: '2026-12-14', items: [] }) };

/**
One card for each person in the family, as the server lists them.
*/
function usePersonChoices() {
  const family = useFamily();
  if (family.isSample) return [];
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

export const quickTodosWidget = defineWidget({
  id: 'me.todos',
  name: 'Quick to-dos',
  sizes: ['2x1', '2x2', '1x2', '1x1'],
  isPersonal: true,
  parse: noSettings,
  Component: QuickTodosTile,
  Preview: QuickTodosPreview,
  emptyState: noTodos,
});
