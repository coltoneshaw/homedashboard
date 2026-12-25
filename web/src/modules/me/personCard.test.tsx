import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { person, personList, todo, todoList } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import type { Todo } from '@/lib/wire';
import { meModule } from './module';
import { personWidget } from './widgets';

// A household the old built-in cards never knew: Sam is 21, a kid.
const SAM = 21;
const household = personList({
  people: [
    person({ id: 7, name: 'Robin', initial: 'R', role: 'parent' }),
    person({ id: SAM, name: 'Sam', initial: 'S', color: '#9be7b8', role: 'kid', hasPin: false }),
  ],
});

// What the old built-in cards showed, none of which this household made.
const builtIn = [
  /Move 3 times a week/,
  /Half marathon/,
  /Read 20 books/,
  /Ride a bike/,
  /Make my bed/,
  /Feed the dogs/,
];

function Cards({ personId, size }: { personId: number; size: '2x1' | '1x2' }) {
  return (
    <BoardPage
      board="cards"
      title="Cards"
      defaults={[
        {
          id: `me.person:${String(personId)}`,
          widget: 'me.person',
          size,
          settings: { personId },
        },
      ]}
    />
  );
}

function Choices() {
  const choices = personWidget.useChoices();
  return (
    <ul aria-label="Choices">
      {choices.map((choice) => (
        <li key={choice.id}>{choice.label}</li>
      ))}
    </ul>
  );
}

const host = defineModule({
  id: 'cards',
  name: 'Cards',
  routes: [
    { path: '/wide', Component: () => <Cards personId={SAM} size="2x1" /> },
    // Two rows tall: where the card used to add a goal line under the list.
    { path: '/tall', Component: () => <Cards personId={SAM} size="1x2" /> },
    { path: '/stranger', Component: () => <Cards personId={4} size="2x1" /> },
    { path: '/choices', Component: Choices },
  ],
});

function render(at: string, items: readonly Todo[]) {
  renderModule(host, {
    at,
    beside: [meModule],
    who: 'wall',
    api: {
      'GET /people': () => household,
      'GET /todos': ({ query }) =>
        todoList({
          items: items.filter((item) => String(item.personId) === query.get('personId')),
        }),
    },
  });
}

describe("a person's card", () => {
  // Each row is what the server sends for Sam; the card shows that and nothing else.
  const rows = [
    {
      what: 'a chore, a goal step and a task',
      items: [
        todo({ source: 'chore', id: '1', title: 'Water the ferns', personId: SAM }),
        todo({ source: 'goal', id: '2', title: 'Practice scales', personId: SAM }),
        todo({ source: 'task', id: '3', title: 'Return the library book', personId: SAM }),
      ],
      shown: ['Water the ferns', 'Practice scales', 'Return the library book'],
      at: '/wide',
    },
    {
      what: "someone else's row is not Sam's",
      items: [
        todo({ source: 'chore', id: '1', title: 'Water the ferns', personId: SAM }),
        todo({ source: 'task', id: '4', title: 'Call the plumber', personId: 7 }),
      ],
      shown: ['Water the ferns'],
      at: '/wide',
    },
    { what: 'a fresh household, on a tall card: nothing yet', items: [], shown: [], at: '/tall' },
  ] as const;

  it.each(rows)('$what', async ({ items, shown, at }) => {
    render(at, items);
    if (shown.length === 0) expect(await screen.findByText('Nothing to do today')).toBeVisible();
    for (const title of shown)
      expect(await screen.findByRole('checkbox', { name: new RegExp(title) })).toBeVisible();
    expect(screen.queryByText('Call the plumber')).not.toBeInTheDocument();
    // No goal line, and nothing this household did not make.
    for (const words of builtIn) expect(screen.queryByText(words)).not.toBeInTheDocument();
  });

  it('holds its place, never nothing, while the family is on its way', async () => {
    renderModule(host, {
      at: '/wide',
      beside: [meModule],
      who: 'wall',
      api: {
        'GET /people': () => new Promise<never>(() => undefined),
        'GET /todos': () => todoList({ items: [] }),
      },
    });
    expect(await screen.findByText('Loading the family')).toBeInTheDocument();
  });

  it('draws its waiting frame, never nothing, while the list is on its way', async () => {
    renderModule(host, {
      at: '/wide',
      beside: [meModule],
      who: 'wall',
      api: {
        'GET /people': () => household,
        'GET /todos': () => new Promise<never>(() => undefined),
      },
    });
    expect(await screen.findByText('Loading')).toBeInTheDocument();
  });

  it('draws no card for someone the server does not list', async () => {
    render('/stranger', []);
    await screen.findByRole('heading', { name: 'Cards' });
    await new Promise((resolve) => setTimeout(resolve, 200));
    // The built-in cards had a Wren at 4; this household has nobody there.
    expect(screen.queryByText('Nothing to do today')).not.toBeInTheDocument();
    expect(screen.queryByText('Wren')).not.toBeInTheDocument();
  });

  it('offers a card for each person the server lists, and no one else', async () => {
    render('/choices', []);
    const list = await screen.findByRole('list', { name: 'Choices' });
    expect(await within(list).findByText('Sam')).toBeVisible();
    expect(
      within(list)
        .getAllByRole('listitem')
        .map((item) => item.textContent),
    ).toEqual(['Robin', 'Sam']);
  });
});
