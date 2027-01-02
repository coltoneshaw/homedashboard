import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import type { BoardItem, OutputAnswer } from '@/lib/wire';
import { ArrangeButton, Board, useBoardLayout, useFamily } from '@/shared/board';
import { Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  moduleEntry,
  moduleList,
  moneyShare,
  outputAnswer,
  outputStatus,
  person,
  session,
  themes,
} from '@/test/wireFixtures';
import { PlaygroundPage } from './PlaygroundPage';

// No wait between steps: each click is one tick, not a timer.
const user = userEvent.setup({ delay: null });

const swimming = {
  id: 'basics.progress:1',
  widget: 'basics.progress',
  size: '1x1',
  settings: { title: 'Swimming lessons', follow: '', done: 6, of: 10, drawing: 'ring' },
} as const;

function AnyBoard() {
  const layout = useBoardLayout('test.any', { defaults: [swimming] });
  return <Board layout={layout} isArranging />;
}

function AddBoard() {
  const layout = useBoardLayout('test.add', {
    defaults: [{ id: 'basics.note:1', widget: 'basics.note', size: '1x1' }],
  });
  const [isArranging, setArranging] = useState(true);
  // Only the note is offered, so the gallery draws one card, not every widget.
  return (
    <>
      <ArrangeButton layout={layout} isArranging={isArranging} onChange={setArranging} />
      <Board layout={layout} isArranging={isArranging} palette={['basics.note']} />
    </>
  );
}

function LinkedBoard() {
  const layout = useBoardLayout('test.wall', {
    defaults: [
      { ...swimming, settings: { ...swimming.settings, follow: 'money.category.c-groceries' } },
    ],
  });
  return <Board layout={layout} />;
}

// The server offers Money's shares and answers every ask with the Groceries
// budget, 52% used, as it answers.
function groceries(answer: Partial<OutputAnswer> = {}) {
  return {
    'GET /outputs': () => ({ outputs: [moneyShare()] }),
    'GET /outputs/read': ({ query }: { query: URLSearchParams }) => ({
      answers: (JSON.parse(query.get('ask') ?? '[]') as { key: string }[]).map(({ key }) =>
        outputAnswer({
          key,
          name: 'Groceries budget',
          valueMilli: 52_000,
          words: 'of the limit used',
          status: outputStatus({ tone: 'good' }),
          months: [],
          ...answer,
        }),
      ),
    }),
  } as const;
}

describe('PlaygroundPage', () => {
  // The server lets a parent arrange; a test that wants otherwise stubs the board itself.
  beforeEach(() => {
    stubApi({ 'GET /boards/{key}': () => board({ canArrange: true }) });
  });

  it('starts with one of each tile a parent fills in', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    expect(screen.getByRole('heading', { name: 'Widget playground' })).toBeVisible();
    expect(await screen.findByText('Press Arrange.')).toBeVisible();
    expect(screen.getByText('until the camping trip')).toBeVisible();
    expect(screen.getByText('read this year')).toBeVisible();
    expect(screen.getByRole('img', { name: 'Swimming lessons: 60 percent' })).toBeVisible();
  });

  it('shows each widget in the gallery as it would look, and adds it', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    // Only the first kinds start open: open the rest.
    const folded = within(gallery).queryAllByRole('button', { expanded: false });
    for (const fold of folded) {
      await user.click(fold);
    }
    // Each is drawn as it would look, with words a family might write.
    expect(within(gallery).getByText('Gran comes on Sunday.')).toBeVisible();
    await user.click(within(gallery).getByRole('button', { name: 'Put A note on this page' }));
    // A note is filled in first, then put on.
    const editor = await screen.findByRole('dialog', { name: 'Set up a tile: A note' });
    await user.type(within(editor).getByRole('textbox', { name: 'Words' }), 'Pack the tent');
    await user.click(within(editor).getByRole('button', { name: 'Save' }));
    expect(await screen.findAllByRole('button', { name: 'Note' })).toHaveLength(1);
  });

  it('adds the same widget more than once, each a tile of its own', async () => {
    renderUi(<AddBoard />);
    await user.click(await screen.findByRole('button', { name: 'Add a tile' }));
    await user.click(await screen.findByRole('button', { name: 'Put A note on this page' }));
    // A note is filled in first, and goes on when saved.
    const editor = await screen.findByRole('dialog', { name: 'Set up a tile: A note' });
    await user.click(within(editor).getByRole('button', { name: 'Save' }));
    expect(await screen.findAllByRole('button', { name: 'Note' })).toHaveLength(2);
  });

  it('sets the size of the grid on a picture of it', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: /^More(:|$)/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Grid size: 6 across, 3 down' }));
    const picker = await screen.findByRole('dialog', { name: 'Size of the grid' });
    expect(within(picker).getByRole('button', { name: '6 across, 3 down' })).toBePressed();
    await user.click(within(picker).getByRole('button', { name: '7 across, 4 down' }));
    await user.click(await screen.findByRole('button', { name: /^More(:|$)/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Grid size: 7 across, 4 down' }));
    // A board can also be on no grid at all, its rows sharing the screen.
    await user.click(await screen.findByRole('button', { name: 'No grid' }));
    await user.click(await screen.findByRole('button', { name: /^More(:|$)/ }));
    expect(await screen.findByRole('menuitem', { name: 'Grid size: none' })).toBeVisible();
  });

  it('changes what a tile says from its settings', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Books' }));
    await user.click(screen.getByRole('button', { name: 'Settings for Books' }));
    const panel = await screen.findByRole('dialog');
    const title = within(panel).getByRole('textbox', { name: 'Title' });
    await user.clear(title);
    await user.type(title, 'Films');
    await user.click(within(panel).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('button', { name: 'Films' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Books' })).toBeNull();
  });

  it('does not save a setting that is wrong, and says why', async () => {
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Countdown' }));
    await user.click(screen.getByRole('button', { name: 'Settings for Countdown' }));
    const panel = await screen.findByRole('dialog');
    const day = within(panel).getByRole('textbox', { name: 'The day' });
    await user.clear(day);
    await user.type(day, 'June');
    await user.click(within(panel).getByRole('button', { name: 'Save' }));
    expect(within(panel).getByText('Write the day as 2027-06-14')).toBeVisible();
    expect(screen.getByText('until the camping trip')).toBeVisible();
  });

  it('does not ask for a link when the server sends this reader no numbers', async () => {
    stubApi({
      'GET /boards/{key}': () => board({ canArrange: true }),
      'GET /outputs': () => ({ outputs: [] }),
    });
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Swimming lessons' }));
    await user.click(screen.getByRole('button', { name: 'Settings for Swimming lessons' }));
    const panel = await screen.findByRole('dialog');
    // Money's numbers are the only ones there are, and none is this reader's to see.
    expect(within(panel).getByRole('textbox', { name: /Done so far/ })).toBeVisible();
    expect(within(panel).queryByRole('combobox', { name: 'Linked to' })).toBeNull();
  });

  it('links a tile to any number the server sends this reader, on any board', async () => {
    stubApi(groceries());
    renderUi(<AnyBoard />);
    await user.click(await screen.findByRole('button', { name: 'Swimming lessons' }));
    await user.click(await screen.findByRole('button', { name: 'Settings for Swimming lessons' }));
    const panel = await screen.findByRole('dialog');
    await user.selectOptions(
      await within(panel).findByRole('combobox', { name: 'Linked to' }),
      'Money: Groceries budget',
    );
    // The tile beside the form shows the link before it is kept, and the
    // numbers typed by hand are no longer asked for.
    expect(await within(panel).findByText('52% of the limit used')).toBeVisible();
    expect(within(panel).queryByRole('textbox', { name: /Done so far/ })).toBeNull();
    // With no title of its own it is named after what it is linked to.
    await user.clear(within(panel).getByRole('textbox', { name: 'Title' }));
    await user.click(within(panel).getByRole('button', { name: 'Save' }));
    expect(screen.getByRole('img', { name: 'Groceries budget: 52 percent' })).toBeVisible();
    // How the budget is going rides on the tile, in the budget's own words,
    // once the tile is put down and its own corner is clear again.
    await user.keyboard('{Escape}');
    expect(screen.getByText(/^(On track|Needs a push|Behind)$/)).toBeVisible();
  });

  it('says only that the number is not available when the server does not send it here', async () => {
    // The wall with nobody signed in: the category is not for everyone, and
    // nothing says what is hidden.
    stubApi({
      'GET /boards/{key}': () => board({ canArrange: true }),
      ...groceries({ standing: 'unavailable', name: '', words: '' }),
    });
    renderUi(<LinkedBoard />);
    expect(await screen.findByText('Not available here')).toBeVisible();
    expect(screen.queryByText('This is no longer there')).toBeNull();
    expect(screen.queryByText(/of the limit used/)).toBeNull();
  });

  it('shows the number on a linked tile to a reader the server sends it to', async () => {
    stubApi(groceries());
    renderUi(<LinkedBoard />);
    expect(await screen.findByRole('img', { name: 'Swimming lessons: 52 percent' })).toBeVisible();
  });
});

// The made-up family: Alex and Jo are parents with PINs, Fi and Wren are
// kids without.
const ALEX = 11;
const FI = 13;
const family = [
  person({ id: ALEX, name: 'Alex', initial: 'A', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
  person({ id: 12, name: 'Jo', initial: 'J', color: '#ffb3d4', role: 'parent', leftCount: 0 }),
  person({
    id: FI,
    name: 'Fi',
    initial: 'F',
    color: '#9be7b8',
    role: 'kid',
    hasPin: false,
    leftCount: 0,
  }),
  person({
    id: 14,
    name: 'Wren',
    initial: 'W',
    color: '#cbb8ff',
    role: 'kid',
    hasPin: false,
    leftCount: 0,
  }),
];

// Says whether the server has named the family yet.
function FamilySource() {
  const family = useFamily();
  return <Text>{family.status === 'ready' ? 'Family from the server' : 'No family yet'}</Text>;
}

const THING = 'design.thing.1';
const TEMPLATE = 'design.thing.template';

/**
The server for the playground: the wall with whoever is here, the two
boards (the thing's and the template it starts from, neither stored), Money
on or off, and every board it was sent and every face tapped.
*/
function playground({
  canArrange = true,
  isMoneyOn = true,
}: { canArrange?: boolean; isMoneyOn?: boolean } = {}) {
  const wall: { personId?: number } = {};
  const stored = new Map<string, BoardItem[]>();
  const sent = { puts: [] as { key: string; items: BoardItem[] }[], faces: [] as number[] };
  const who = () => {
    const here = family.find((each) => each.id === wall.personId);
    return session(
      here === undefined
        ? {}
        : { kind: 'pin', personId: here.id, role: here.role, canAdmin: here.role === 'parent' },
    );
  };
  stubApi({
    'GET /session': () => who(),
    'GET /people': () => ({ people: family }),
    'GET /themes': () => themes({ themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /modules': () =>
      moduleList({
        modules: [
          moduleEntry({
            id: 'money',
            name: 'Money',
            about: '',
            isEnabled: isMoneyOn,
            isCore: false,
            pages: ['/money'],
          }),
        ],
      }),
    'GET /outputs': () => ({ outputs: [] }),
    'GET /boards/{key}': ({ path }) => {
      const key = path['key'] ?? '';
      const items = stored.get(key);
      return board({
        key,
        isArranged: items !== undefined,
        items: items ?? [],
        canArrange,
        isLocked: false,
      });
    },
    'PUT /boards/{key}': ({ path, body }) => {
      const key = path['key'] ?? '';
      sent.puts.push({ key, items: body.items });
      stored.set(key, body.items);
      return board({ key, isArranged: true, items: body.items, canArrange, isLocked: false });
    },
    'POST /session/face': ({ body }) => {
      sent.faces.push(body.personId);
      wall.personId = body.personId;
      return who();
    },
  });
  return sent;
}

describe('PlaygroundPage, every part together', () => {
  it('shows someone who may arrange a board for one thing, with its kept tile and Add a tile', async () => {
    playground();
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    // The thing's own tile is on its board, and Add a tile is in the bar.
    expect(await screen.findByText(/Three nights by the lake/)).toBeVisible();
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(screen.getByRole('button', { name: 'Add a tile' })).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Books' }));
    expect(screen.getByRole('button', { name: 'Settings for Books' })).toBeVisible();
    // Every tile can be taken off but the one the board keeps.
    expect(screen.getByRole('button', { name: 'Take Books off this page' })).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'The camping trip' }));
    expect(
      screen.queryByRole('button', { name: 'Take The camping trip off this page' }),
    ).not.toBeInTheDocument();
  });

  it('shows the tiles and no Arrange to someone who may not arrange it', async () => {
    playground({ canArrange: false });
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    expect(await screen.findByText(/Three nights by the lake/)).toBeVisible();
    expect(screen.getByText('read this year')).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('button', { name: 'Add a tile' })).not.toBeInTheDocument();
  });

  it('suggests what the page thinks belongs, less what is there', async () => {
    playground();
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    const group = within(gallery).getByRole('heading', {
      name: 'Suggested for this page',
    }).parentElement;
    if (!group) throw new Error('no suggested group');
    // Counts and figures is already on the board, so two of the three are offered.
    expect(
      within(group)
        .getAllByRole('button', { name: /^Add the suggested / })
        .map((each) => each.getAttribute('aria-label')),
    ).toEqual(['Add the suggested A note', 'Add the suggested A number']);
    await user.click(within(group).getByRole('button', { name: 'Add the suggested A note' }));
    expect(await screen.findByText('The tent, the stove, four sleeping bags.')).toBeVisible();
  });

  it("saves the layout as the template without the thing's own tile", async () => {
    const sent = playground();
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: /^More(:|$)/ }));
    await user.click(
      await screen.findByRole('menuitem', { name: 'Use this layout for every trip' }),
    );
    await user.click(await screen.findByRole('button', { name: 'Use this layout' }));
    await waitFor(() => {
      expect(sent.puts.map((each) => each.key)).toEqual([TEMPLATE]);
    });
    const widgets = sent.puts[0]?.items.map((each) => each.widget) ?? [];
    expect(widgets).toContain('design.list');
    expect(widgets).not.toContain('design.about');
  });

  it('opens the thing as a board in a sheet and arranges it there', async () => {
    const sent = playground();
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    await user.click(
      await screen.findByRole('button', { name: 'Open The camping trip full screen' }),
    );
    // The sheet is named by its title and the word after it.
    const sheet = await screen.findByRole('dialog', { name: 'The camping trip June' });
    expect(within(sheet).getByText('June')).toBeVisible();
    await user.click(within(sheet).getByRole('button', { name: 'Arrange' }));
    await user.click(within(sheet).getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    await user.click(within(gallery).getByRole('button', { name: 'Add the suggested A number' }));
    await waitFor(() => {
      expect(sent.puts.map((each) => each.key)).toEqual([THING]);
    });
    expect(sent.puts[0]?.items.map((each) => each.id)).toContain('basics.number:nights');
    // The gallery closed and the sheet is still open, with the tile on its board.
    expect(screen.getByRole('dialog', { name: 'The camping trip June' })).toBeVisible();
    expect(within(sheet).getByText('under canvas')).toBeVisible();
  });

  it('hides every figure on the page from the eye', async () => {
    playground();
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    expect(await screen.findByText('$240')).toBeVisible();
    const strip = { name: 'Things packed: 14 packed, 1 missing, 9 to pack' };
    expect(screen.getByRole('img', strip)).toBeVisible();
    // Books' big number.
    expect(screen.getByText('12')).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Hide the numbers' }));
    // The sentence's figures, the strip's counts and the big number on Books.
    expect(screen.queryByText('$240')).not.toBeInTheDocument();
    expect(screen.queryByText('$400')).not.toBeInTheDocument();
    expect(
      screen.getByRole('img', { name: 'Things packed: packed, missing, to pack' }),
    ).toBeVisible();
    expect(screen.queryByText('12')).not.toBeInTheDocument();
    expect(screen.getByText('read this year')).toBeVisible();
    expect(screen.getAllByRole('img', { name: 'Hidden' }).length).toBeGreaterThanOrEqual(4);
    await user.click(screen.getByRole('button', { name: 'Show the numbers' }));
    expect(screen.getByText('$240')).toBeVisible();
    expect(screen.getByRole('img', strip)).toBeVisible();
    expect(screen.queryByRole('img', { name: 'Hidden' })).not.toBeInTheDocument();
  });

  it('asks who it is, signs a kid in by face, and runs', async () => {
    const sent = playground();
    renderUi(
      <>
        <PlaygroundPage />
        <FamilySource />
      </>,
      { route: '/design/widgets' },
    );
    // The sample family has the same names, so wait for the people the server sent.
    await screen.findByText('Family from the server');
    const dock = within(screen.getByRole('navigation', { name: 'Screens' }));
    await user.click(screen.getByRole('button', { name: 'Water the plants' }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    await user.click(within(question).getByText('Fi'));
    expect(await screen.findByText('Fi watered the plants')).toBeVisible();
    expect(sent.faces).toEqual([FI]);
    await waitFor(() => {
      expect(dock.getByRole('button', { name: 'Signed in: Fi' })).toBeVisible();
    });
    expect(dock.getByRole('button', { name: 'Done' })).toBeVisible();
  });

  it('leaves out the tile that needs a module that is off', async () => {
    playground({ isMoneyOn: false });
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    expect(await screen.findByText(/Three nights by the lake/)).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByText('Only here while Money is on.')).not.toBeInTheDocument();
    });
    expect(screen.getByText('Not watered yet')).toBeVisible();
  });

  it('shows the tile that needs a module while it is on', async () => {
    playground({ isMoneyOn: true });
    renderUi(<PlaygroundPage />, { route: '/design/widgets' });
    expect(await screen.findByText('Only here while Money is on.')).toBeVisible();
  });
});
