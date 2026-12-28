import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { BoardItem } from '@/lib/wire';
import { useAskParent, useModuleSettings, useSaveModuleSettings } from '@/shared/board';
import type { BoardSubject } from '@/shared/board';
import { everySize, Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { board, boardItem, session } from '@/test/wireFixtures';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { BoardPage } from './BoardPage';
import { resetBoards, useBoardLayout } from './boardStore';
import { useFrame } from './frame';
import { useSession } from './useSession';
import { fieldSettings } from './fieldSettings';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget, noSettings } from './widget';
import type { Placement } from './widget';
import { WidgetTile } from './WidgetTile';

const pets = ['Rex', 'Tom'];

const clock = defineWidget({
  id: 'sample.clock',
  name: 'The clock',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  Component: ({ size }) => (
    <WidgetTile label="Clock">
      <Text>{`Clock at ${size}`}</Text>
    </WidgetTile>
  ),
});

const pet = defineWidget({
  id: 'sample.pet',
  name: 'A pet',
  sizes: ['1x1'],
  parse: (raw) => ({ name: typeof raw === 'string' ? raw : 'nobody' }),
  useChoices: () =>
    pets.map((name) => ({
      id: `sample.pet:${name}`,
      label: name,
      settings: name,
    })),
  Component: ({ settings }) => (
    <WidgetTile label={settings.name}>
      <Text>{`Feed ${settings.name}`}</Text>
    </WidgetTile>
  ),
});

const sample = defineModule({
  id: 'sample',
  name: 'Sample',
  widgets: [clock, pet],
});

const defaults: readonly Placement[] = [
  { id: 'sample.clock', widget: 'sample.clock', size: '1x1' },
  { id: 'sample.pet:Rex', widget: 'sample.pet', size: '1x1', settings: 'Rex' },
  {
    id: 'sample.pet:Gone',
    widget: 'sample.pet',
    size: '1x1',
    settings: 'Gone',
  },
  { id: 'other.thing', widget: 'other.thing', size: '1x1' },
];

function SampleBoard({
  follows,
  fits = false,
}: {
  follows?: readonly Placement[];
  fits?: boolean;
}) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('sample', {
    defaults,
    ...(follows && { follows }),
  });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} fits={fits} />
    </RegistryProvider>
  );
}

// The server lets a parent arrange; a test that wants otherwise stubs the board itself.
beforeEach(() => {
  stubApi({ 'GET /boards/{key}': () => board({ canArrange: true }) });
});

const labels = () => screen.getAllByText(/^(Clock at|Feed )/).map((each) => each.textContent);

/**
Picks a tile while arranging, by the press over it named for it. A tile
already picked keeps the focus and stays picked.
*/
async function pickTile(name: string) {
  const press = screen.getByRole('button', { name });
  if (press.getAttribute('aria-pressed') === 'true') press.focus();
  else await userEvent.click(press);
}

async function moveTile(name: string, way: 'earlier' | 'later') {
  await pickTile(name);
  await userEvent.keyboard(way === 'earlier' ? '{ArrowLeft}' : '{ArrowRight}');
}

async function takeOff(name: string) {
  await pickTile(name);
  await userEvent.click(screen.getByRole('button', { name: `Take ${name} off this page` }));
  await userEvent.click(await screen.findByRole('button', { name: 'Take it off' }));
}

async function openMore() {
  await userEvent.click(screen.getByRole('button', { name: /^More/ }));
}

describe('Board', () => {
  it('draws each tile with its widget, in the shape the layout gives it', async () => {
    renderUi(<SampleBoard />);
    await waitFor(() => {
      expect(labels()).toEqual(['Clock at 1x1', 'Feed Rex']);
    });
  });

  it('leaves off a tile whose choice has gone or whose module is not there', () => {
    renderUi(<SampleBoard />);
    expect(screen.queryByText('Feed Gone')).not.toBeInTheDocument();
    expect(screen.queryByText('Feed nobody')).not.toBeInTheDocument();
  });

  it('says a board still waiting for its answer is taking long, and asks again on Try again', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      let asked = 0;
      stubApi({
        // The first answer never comes (the connection is stuck); the next one does.
        'GET /boards/{key}': () => {
          asked += 1;
          return asked === 1
            ? new Promise<ReturnType<typeof board>>(() => undefined)
            : board({ canArrange: true });
        },
      });
      renderUi(<SampleBoard />);
      await act(async () => {
        await vi.advanceTimersByTimeAsync(9000);
      });
      expect(screen.getAllByText('Still loading').length).toBeGreaterThan(0);
      await userEvent
        .setup({ advanceTimers: vi.advanceTimersByTime })
        .click(screen.getByRole('button', { name: 'Try again' }));
      await waitFor(() => {
        expect(labels()).toEqual(['Clock at 1x1', 'Feed Rex']);
      });
      expect(asked).toBe(2);
    } finally {
      vi.useRealTimers();
    }
  });

  // A held tile scrolls the board a few pixels at a time; snapping to rows
  // (TileGrid.module.css, on a fitted board) would pull each step back.
  it.each([
    { arranging: false, snaps: true },
    { arranging: true, snaps: false },
  ])('arranging $arranging: the room snaps to rows: $snaps', async ({ arranging, snaps }) => {
    const { container } = renderUi(<SampleBoard fits />);
    if (arranging) await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    const room = container.querySelector('[data-board]');
    expect(room?.hasAttribute('data-arranging')).toBe(!snaps);
  });

  // Every page but a fitted one keeps the Add square after its tiles while arranging.
  it.each([{ fits: false }, { fits: true }])(
    'fits $fits: arranging shows the Add square after the tiles',
    async ({ fits }) => {
      const { container } = renderUi(<SampleBoard fits={fits} />);
      await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
      expect(container.querySelector('[data-board]') !== null).toBe(fits);
      const add = screen.getByRole('button', { name: 'Add a widget' });
      const grid = add.closest('[data-fill]');
      expect(grid?.lastElementChild?.contains(add)).toBe(true);
    },
  );

  // Only a page that fits its window marks its board; every other page is as it was.
  it.each([
    { fits: true, marked: true },
    { fits: false, marked: false },
  ])('fits $fits: the board is marked to fit its window: $marked', ({ fits, marked }) => {
    const { container } = renderUi(<SampleBoard fits={fits} />);
    expect(container.querySelector('[data-board]') !== null).toBe(marked);
  });

  it('shows no arranging controls until a parent arranges', () => {
    renderUi(<SampleBoard />);
    expect(screen.queryByRole('button', { name: 'Rex' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Add a tile' })).not.toBeInTheDocument();
  });

  // A board that fits its window moves tiles the same way: a tile moved past
  // the last on its page goes to the next page, and the dots stay.
  it.each([{ fits: false }, { fits: true }])(
    'fits $fits: moves, removes and puts back tiles while arranging',
    async ({ fits }) => {
      renderUi(<SampleBoard fits={fits} />);
      await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
      await moveTile('Rex', 'earlier');
      expect(labels()).toEqual(['Feed Rex', 'Clock at 1x1']);
      await takeOff('Clock');
      expect(labels()).toEqual(['Feed Rex']);
      await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
      await userEvent.click(
        await screen.findByRole('button', { name: 'Put The clock on this page' }),
      );
      // The gallery closes on each pick, so the board is seen before the next.
      await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
      await userEvent.click(await screen.findByRole('button', { name: 'Put Tom on this page' }));
      expect(labels()).toEqual(['Feed Rex', 'Clock at 1x1', 'Feed Tom']);
      await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
      await screen.findByRole('dialog', { name: 'Add a tile' });
      expect(screen.queryByRole('button', { name: /^Put / })).not.toBeInTheDocument();
      expect(screen.getByText('Everything is already on this page.')).toBeInTheDocument();
    },
  );

  it('keeps exactly the tiles a following board is told to show', async () => {
    const follows: readonly Placement[] = [
      {
        id: 'sample.pet:Tom',
        widget: 'sample.pet',
        size: '1x1',
        settings: 'Tom',
      },
      {
        id: 'sample.pet:Rex',
        widget: 'sample.pet',
        size: '1x1',
        settings: 'Rex',
      },
    ];
    renderUi(<SampleBoard follows={follows} />);
    // Rex was already in the stored layout, so he keeps his place; Tom joins after.
    await waitFor(() => {
      expect(labels()).toEqual(['Feed Rex', 'Feed Tom']);
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await pickTile('Rex');
    expect(
      screen.queryByRole('button', { name: 'Take Rex off this page' }),
    ).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    expect(await screen.findByText(/nothing can be added by hand/)).toBeVisible();
  });

  it('shows the arrangement the server keeps, and saves a change to it', async () => {
    const saved: unknown[] = [];
    let arranged = {
      key: 'sample',
      isArranged: true,
      canArrange: true,
      isLocked: false,
      grid: { across: 7, down: 3 },
      items: [
        {
          id: 'sample.pet:Tom',
          widget: 'sample.pet',
          size: '1x1',
          settings: 'Tom',
        },
        { id: 'sample.clock', widget: 'sample.clock', size: '2x1' },
        { id: 'sample.old', widget: 'sample.clock', size: '9x9' },
      ],
    };
    stubApi({
      'GET /boards/{key}': () => arranged,
      'PUT /boards/{key}': () => {
        saved.push('put');
        arranged = {
          ...arranged,
          items: arranged.items.slice(0, 2).toReversed(),
        };
        return arranged;
      },
    });
    renderUi(<SampleBoard />);
    // The shape this build does not know is left off; the rest is as saved.
    expect(await screen.findByText('Clock at 2x1')).toBeVisible();
    expect(labels()).toEqual(['Feed Tom', 'Clock at 2x1']);

    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    // The grid it was put on comes back with it.
    await openMore();
    expect(
      await screen.findByRole('menuitem', { name: 'Grid size: 7 across, 3 down' }),
    ).toBeVisible();
    await userEvent.keyboard('{Escape}');
    await moveTile('Clock', 'earlier');
    expect(labels()).toEqual(['Clock at 2x1', 'Feed Tom']);
    await waitFor(() => {
      expect(saved).toHaveLength(1);
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('saves the times of a tile and of the whole view', async () => {
    const saved: unknown[] = [];
    stubApi({
      'GET /boards/{key}': () =>
        board({
          key: 'sample',
          isArranged: true,
          canArrange: true,
          isLocked: false,
          items: [
            boardItem({ id: 'sample.clock', widget: 'sample.clock', size: '1x1' }),
            boardItem({
              id: 'sample.pet:Tom',
              widget: 'sample.pet',
              size: '1x1',
              settings: 'Tom',
            }),
          ],
        }),
      'PUT /boards/{key}': ({ body }) => {
        saved.push(body);
        return board({
          key: 'sample',
          isArranged: true,
          canArrange: true,
          isLocked: false,
          items: body.items,
        });
      },
    });
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));

    await pickTile('Clock');
    await userEvent.click(screen.getByRole('button', { name: 'When Clock shows' }));
    await userEvent.click(screen.getByRole('button', { name: 'Only at set times' }));
    fireEvent.pointerDown(screen.getByRole('button', { name: 'Mon 6 AM' }));
    fireEvent.pointerUp(screen.getByRole('button', { name: 'Mon 6 AM' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(saved).toHaveLength(1);
    });
    expect(saved[0]).toMatchObject({
      items: [
        {
          id: 'sample.clock',
          schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' },
        },
        {},
      ],
    });

    await userEvent.keyboard('{Escape}');
    await openMore();
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Schedule' }));
    await screen.findByRole('dialog', { name: 'When should this show?' });
    await userEvent.click(screen.getByRole('button', { name: 'Only at set times' }));
    fireEvent.pointerDown(screen.getByRole('button', { name: 'Tue 7 AM' }));
    fireEvent.pointerUp(screen.getByRole('button', { name: 'Tue 7 AM' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(saved).toHaveLength(2);
    });
    expect(saved[1]).toMatchObject({
      schedule: { hours: [0, 128, 0, 0, 0, 0, 0] },
    });
  });

  it('names each tile by what it shows in the picker and the list of what is scheduled', async () => {
    const timed = { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' as const };
    stubApi({
      'GET /boards/{key}': () =>
        board({
          key: 'sample',
          isArranged: true,
          canArrange: true,
          isLocked: false,
          items: [
            boardItem({ id: 'sample.clock', widget: 'sample.clock', size: '1x1' }),
            boardItem({
              id: 'sample.pet:Tom',
              widget: 'sample.pet',
              size: '1x1',
              settings: 'Tom',
              schedule: timed,
            }),
            boardItem({
              id: 'sample.pet:Rex',
              widget: 'sample.pet',
              size: '1x1',
              settings: 'Rex',
            }),
          ],
        }),
    });
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await pickTile('Clock');
    await userEvent.click(screen.getByRole('button', { name: 'When Clock shows' }));
    // The tile with times is named for the pet, not for the widget that draws every pet.
    expect(await screen.findAllByText('Tom')).not.toHaveLength(0);
    await userEvent.click(screen.getByRole('button', { name: 'Only at set times' }));
    await userEvent.click(screen.getByRole('button', { name: 'Another tile shows' }));
    const picker = screen.getByRole('group', {
      name: 'Which tile shows in its place',
    });
    expect(within(picker).getByRole('button', { name: 'Rex' })).toBeInTheDocument();
    expect(within(picker).getByRole('button', { name: 'Tom' })).toBeInTheDocument();
    expect(within(picker).queryByRole('button', { name: 'A pet' })).not.toBeInTheDocument();
  });

  it('keeps a change on this screen and says so when it cannot be saved', async () => {
    stubApi({
      'GET /boards/{key}': () =>
        board({
          key: 'sample',
          isArranged: false,
          items: [],
          canArrange: true,
          isLocked: false,
        }),
      'PUT /boards/{key}': () => refuse(403, 'Needs a parent.'),
    });
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await moveTile('Rex', 'earlier');
    expect(labels()).toEqual(['Feed Rex', 'Clock at 1x1']);
    expect(await screen.findByRole('alert')).toHaveTextContent('Needs a parent.');
  });

  it('offers arranging only to someone the server says may arrange the board', async () => {
    let canArrange = false;
    stubApi({
      'GET /boards/{key}': () =>
        board({
          key: 'sample',
          isArranged: false,
          items: [],
          canArrange,
          isLocked: false,
        }),
    });
    const first = renderUi(<SampleBoard />);
    // The tiles are there for everyone; the way to move them is not.
    expect(await screen.findByText('Feed Rex')).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('button', { name: 'Rex' })).not.toBeInTheDocument();
    first.unmount();

    canArrange = true;
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(screen.getByRole('button', { name: 'Rex' })).toBeVisible();
  });
});

const kept: readonly Placement[] = [{ id: 'sample.clock', widget: 'sample.clock', size: '1x1' }];

const twoPets: readonly Placement[] = [
  { id: 'sample.pet:Rex', widget: 'sample.pet', size: '1x1', settings: 'Rex' },
  { id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' },
];

function KeptBoard({ follows }: { follows?: readonly Placement[] }) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('sample', {
    defaults: twoPets,
    keeps: kept,
    ...(follows && { follows }),
  });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

/**
Drags a tile's resize corner one cell to the right. jsdom lays nothing out,
so the tile is given a box of one 100-pixel cell and the corner a way to
hold the pointer.
*/
function widenByOneCell(name: string) {
  const corner = screen.getByRole('img', { name: `Drag to resize ${name}` });
  const tile = document.createElement('div');
  tile.getBoundingClientRect = () => DOMRect.fromRect({ x: 0, y: 0, width: 100, height: 100 });
  Object.defineProperty(corner, 'offsetParent', { value: tile });
  corner.setPointerCapture = () => undefined;
  fireEvent.pointerDown(corner, { pointerId: 1, clientX: 100, clientY: 100 });
  fireEvent.pointerMove(corner, { pointerId: 1, clientX: 200, clientY: 100 });
  fireEvent.pointerUp(corner, { pointerId: 1 });
}

describe('A tile the board keeps', () => {
  it('draws a kept tile on a board nobody has arranged', async () => {
    renderUi(<KeptBoard />);
    await waitFor(() => {
      expect(labels()).toEqual(['Clock at 1x1', 'Feed Rex', 'Feed Tom']);
    });
  });

  it('puts a kept tile first on a stored arrangement that lacks it', async () => {
    const puts: unknown[] = [];
    stubApi({
      'GET /boards/{key}': () =>
        board({
          key: 'sample',
          isArranged: true,
          canArrange: true,
          isLocked: false,
          items: [
            boardItem({ id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' }),
          ],
        }),
      'PUT /boards/{key}': ({ body }) => {
        puts.push(body);
        return refuse(500, 'Not expected.');
      },
    });
    renderUi(<KeptBoard />);
    await waitFor(() => {
      expect(screen.queryByText('Feed Rex')).not.toBeInTheDocument();
    });
    await waitFor(() => {
      expect(labels()).toEqual(['Clock at 1x1', 'Feed Tom']);
    });
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(puts).toEqual([]);
  });

  it('still draws the kept tile when every other tile is removed', async () => {
    renderUi(<KeptBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await takeOff('Rex');
    await takeOff('Tom');
    expect(labels()).toEqual(['Clock at 1x1']);
  });

  it("stores a kept tile's place and shape", async () => {
    let arranged = {
      key: 'sample',
      isArranged: false,
      canArrange: true,
      isLocked: false,
      items: [] as BoardItem[],
    };
    stubApi({
      'GET /boards/{key}': () => arranged,
      'PUT /boards/{key}': ({ body }) => {
        arranged = { ...arranged, isArranged: true, items: body.items };
        return arranged;
      },
    });
    const first = renderUi(<KeptBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await moveTile('Clock', 'later');
    widenByOneCell('Clock');
    expect(labels()).toEqual(['Feed Rex', 'Clock at 2x1', 'Feed Tom']);
    await waitFor(() => {
      expect(arranged.items.map(({ id, size }) => `${id} ${size}`)).toEqual([
        'sample.pet:Rex 1x1',
        'sample.clock 2x1',
        'sample.pet:Tom 1x1',
      ]);
    });
    first.unmount();

    resetBoards();
    renderUi(<KeptBoard />);
    expect(await screen.findByText('Clock at 2x1')).toBeVisible();
    expect(labels()).toEqual(['Feed Rex', 'Clock at 2x1', 'Feed Tom']);
  });

  it('offers no way to remove a kept tile', async () => {
    renderUi(<KeptBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await pickTile('Clock');
    expect(screen.getByRole('button', { name: 'Make Clock bigger' })).toBeVisible();
    expect(
      screen.queryByRole('button', { name: 'Take Clock off this page' }),
    ).not.toBeInTheDocument();
    for (const name of ['Rex', 'Tom']) {
      await pickTile(name);
      expect(screen.getByRole('button', { name: `Take ${name} off this page` })).toBeVisible();
    }
  });

  it('keeps exactly the tiles a following board is told to show, whatever it keeps', async () => {
    const follows: readonly Placement[] = [
      { id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' },
      { id: 'sample.pet:Rex', widget: 'sample.pet', size: '1x1', settings: 'Rex' },
    ];
    renderUi(<KeptBoard follows={follows} />);
    // As on a following board with nothing kept: Rex keeps his place, Tom joins after.
    await waitFor(() => {
      expect(labels()).toEqual(['Feed Rex', 'Feed Tom']);
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await pickTile('Rex');
    expect(
      screen.queryByRole('button', { name: 'Take Rex off this page' }),
    ).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    expect(await screen.findByText(/nothing can be added by hand/)).toBeVisible();
  });
});

// A board for one pet, Rex, that starts from the board every pet's page shares.
const ownKey = 'sample.pet.rex';
const templateKey = 'sample.pets';

const forRex = (items: readonly Placement[]): readonly Placement[] =>
  items.map((placement) =>
    placement.widget === 'sample.pet'
      ? { ...placement, id: 'sample.pet:Rex', settings: 'Rex' }
      : placement,
  );

const withoutPets = (items: readonly Placement[]): readonly Placement[] =>
  items.filter((placement) => placement.widget !== 'sample.pet');

function RexBoard({
  startsFrom = templateKey,
  keeps,
}: {
  startsFrom?: string | null;
  keeps?: readonly Placement[];
}) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout(ownKey, {
    defaults: [
      { id: 'sample.clock', widget: 'sample.clock', size: '1x1' },
      { id: 'sample.pet:Rex', widget: 'sample.pet', size: '1x1', settings: 'Rex' },
    ],
    ...(startsFrom !== null && { startsFrom, rewrite: forRex }),
    ...(keeps && { keeps }),
  });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton
        isArranging={isArranging}
        onChange={setIsArranging}
        layout={layout}
        {...(startsFrom !== null && {
          template: { key: startsFrom, label: 'pet', strip: withoutPets },
        })}
      />
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

interface Stored {
  isArranged: boolean;
  canArrange: boolean;
  items: BoardItem[];
  grid?: { across: number; down: number };
}

const nothingStored: Stored = { isArranged: false, canArrange: true, items: [] };

/**
A server that keeps two boards, Rex's and the template, and remembers what it was asked.
*/
function twoBoards({
  own = nothingStored,
  template = nothingStored,
}: {
  own?: Stored;
  template?: Stored | 'missing';
}) {
  const served = {
    own,
    template,
    asked: [] as string[],
    puts: [] as { key: string; items: string[]; grid?: { across: number; down: number } }[],
    deletes: [] as string[],
  };
  stubApi({
    'GET /boards/{key}': ({ path }) => {
      const key = path['key'] ?? '';
      served.asked.push(key);
      const answer = key === templateKey ? served.template : served.own;
      return answer === 'missing'
        ? refuse(404, 'No such board.')
        : { key, isLocked: false, ...answer };
    },
    'PUT /boards/{key}': ({ path, body }) => {
      const key = path['key'] ?? '';
      served.puts.push({
        key,
        items: body.items.map(({ id }) => id),
        ...(body.grid && { grid: body.grid }),
      });
      const stored: Stored = {
        isArranged: true,
        canArrange: true,
        items: body.items,
        ...(body.grid && { grid: body.grid }),
      };
      served[key === templateKey ? 'template' : 'own'] = stored;
      return { key, isLocked: false, ...stored };
    },
    'DELETE /boards/{key}': ({ path }) => {
      served.deletes.push(path['key'] ?? '');
      served.own = nothingStored;
    },
  });
  return served;
}

const templateTiles: BoardItem[] = [
  boardItem({ id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' }),
  boardItem({ id: 'sample.clock', widget: 'sample.clock', size: '2x1' }),
];

describe('A board that starts from another', () => {
  it('starts from the template when it has no arrangement of its own', async () => {
    twoBoards({
      template: {
        isArranged: true,
        canArrange: true,
        items: templateTiles,
        grid: { across: 5, down: 3 },
      },
    });
    renderUi(<RexBoard />);
    // The template's pet tile is put to Rex; its grid comes with it.
    expect(await screen.findByText('Clock at 2x1')).toBeVisible();
    expect(labels()).toEqual(['Feed Rex', 'Clock at 2x1']);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await openMore();
    expect(
      await screen.findByRole('menuitem', { name: 'Grid size: 5 across, 3 down' }),
    ).toBeVisible();
  });

  it('keeps its own arrangement over the template', async () => {
    const served = twoBoards({
      own: {
        isArranged: true,
        canArrange: true,
        items: [boardItem({ id: 'sample.clock', widget: 'sample.clock', size: '2x1' })],
      },
      template: { isArranged: true, canArrange: true, items: templateTiles },
    });
    renderUi(<RexBoard />);
    await waitFor(() => {
      expect(served.asked).toEqual(expect.arrayContaining([ownKey, templateKey]));
    });
    await waitFor(() => {
      expect(labels()).toEqual(['Clock at 2x1']);
    });
  });

  it('falls back to its defaults when no template is stored', async () => {
    const served = twoBoards({ template: 'missing' });
    renderUi(<RexBoard />);
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
    await waitFor(() => {
      expect(served.asked).toContain(templateKey);
    });
    expect(labels()).toEqual(['Clock at 1x1', 'Feed Rex']);
  });

  it('asks for no template when it starts from none', async () => {
    const served = twoBoards({});
    renderUi(<RexBoard startsFrom={null} />);
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(served.asked).toEqual([ownKey]);
    expect(
      screen.queryByRole('button', { name: 'Back to the starting layout' }),
    ).not.toBeInTheDocument();
  });

  it('saves this layout as the template, stripped', async () => {
    const served = twoBoards({});
    renderUi(<RexBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await openMore();
    await userEvent.click(
      await screen.findByRole('menuitem', { name: 'Use this layout for every pet' }),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Use this layout' }));
    await waitFor(() => {
      expect(served.puts).toEqual([{ key: templateKey, items: ['sample.clock'] }]);
    });
    // Nobody arranged this board on its own, so it now starts from what was saved, as every pet's does.
    await waitFor(() => {
      expect(labels()).toEqual(['Clock at 1x1']);
    });
  });

  it('offers saving the template only to someone who may arrange it', async () => {
    twoBoards({});
    const first = renderUi(<RexBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await openMore();
    expect(
      await screen.findByRole('menuitem', { name: 'Use this layout for every pet' }),
    ).toBeVisible();
    first.unmount();

    resetBoards();
    const served = twoBoards({ template: { ...nothingStored, canArrange: false } });
    renderUi(<RexBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await waitFor(() => {
      expect(served.asked).toContain(templateKey);
    });
    await openMore();
    expect(
      await screen.findByRole('menuitem', { name: 'Back to the starting layout' }),
    ).toBeVisible();
    expect(
      screen.queryByRole('menuitem', { name: 'Use this layout for every pet' }),
    ).not.toBeInTheDocument();
  });

  it('goes back to the starting layout', async () => {
    const served = twoBoards({
      own: {
        isArranged: true,
        canArrange: true,
        items: [boardItem({ id: 'sample.clock', widget: 'sample.clock', size: '1x1' })],
      },
      template: { isArranged: true, canArrange: true, items: templateTiles },
    });
    renderUi(<RexBoard />);
    await waitFor(() => {
      expect(labels()).toEqual(['Clock at 1x1']);
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await openMore();
    await userEvent.click(
      await screen.findByRole('menuitem', { name: 'Back to the starting layout' }),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Start again' }));
    await waitFor(() => {
      expect(labels()).toEqual(['Feed Rex', 'Clock at 2x1']);
    });
    expect(served.deletes).toEqual([ownKey]);
    expect(served.puts).toEqual([]);
  });

  it('stops following the template once arranged', async () => {
    const served = twoBoards({
      template: { isArranged: true, canArrange: true, items: templateTiles },
    });
    renderUi(<RexBoard />);
    expect(await screen.findByText('Clock at 2x1')).toBeVisible();
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    // Someone else has changed the template; the save below makes every board read it again.
    served.template = {
      isArranged: true,
      canArrange: true,
      items: [
        boardItem({ id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' }),
      ],
    };
    const asked = served.asked.length;
    await moveTile('Clock', 'earlier');
    await waitFor(() => {
      expect(served.puts).toEqual([{ key: ownKey, items: ['sample.clock', 'sample.pet:Rex'] }]);
    });
    await waitFor(() => {
      expect(served.asked.slice(asked)).toContain(templateKey);
    });
    expect(labels()).toEqual(['Clock at 2x1', 'Feed Rex']);
  });

  it('draws a kept tile on a template that lacks it', async () => {
    twoBoards({
      template: {
        isArranged: true,
        canArrange: true,
        items: [
          boardItem({ id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' }),
        ],
      },
    });
    renderUi(<RexBoard keeps={kept} />);
    await waitFor(() => {
      expect(labels()).toEqual(['Clock at 1x1', 'Feed Rex']);
    });
  });
});

/**
What a tile is told about its board, in words.
*/
function useAbout(): string {
  const frame = useFrame();
  const subject = frame?.subject ? `${frame.subject.kind} ${frame.subject.id}` : 'nothing';
  return `about ${subject}, person ${String(frame?.personId ?? 'none')}`;
}

const reader = defineWidget({
  id: 'design.reader',
  name: 'Reader',
  sizes: ['1x1'],
  parse: noSettings,
  Component: function Reader() {
    const about = useAbout();
    return (
      <WidgetTile label="Reader">
        <Text>{`Reader ${about}`}</Text>
      </WidgetTile>
    );
  },
});

const thing = defineWidget({
  id: 'design.thing',
  name: 'The thing',
  sizes: ['1x1'],
  subject: 'design.thing',
  parse: noSettings,
  Settings: function ThingSettings() {
    const about = useAbout();
    return <Text>{`Setting ${about}`}</Text>;
  },
  Component: function Thing() {
    const about = useAbout();
    return (
      <WidgetTile label="Thing">
        <Text>{`Thing ${about}`}</Text>
      </WidgetTile>
    );
  },
});

const mine = defineWidget({
  id: 'design.mine',
  name: 'Mine',
  sizes: ['1x1'],
  isPersonal: true,
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Mine">
      <Text>Mine</Text>
    </WidgetTile>
  ),
});

const design = defineModule({ id: 'design', name: 'Design', widgets: [reader, thing, mine] });

function ThingBoard({
  subject,
  personId,
  defaults: starting = [],
}: {
  subject?: BoardSubject;
  personId?: number;
  defaults?: readonly Placement[];
}) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('design.thing.7', { defaults: starting });
  const about = {
    ...(subject && { subject }),
    ...(personId !== undefined && { personId }),
  };
  return (
    <RegistryProvider modules={[design]}>
      <ArrangeButton
        isArranging={isArranging}
        onChange={setIsArranging}
        layout={layout}
        {...about}
      />
      <Board layout={layout} isArranging={isArranging} {...about} />
    </RegistryProvider>
  );
}

const offered = async () => {
  await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
  await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
  const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
  return within(gallery)
    .queryAllByRole('button', { name: /^Put / })
    .map((each) => each.getAttribute('aria-label'));
};

describe('A board for one thing', () => {
  it("hands the board's subject to every tile", async () => {
    renderUi(
      <ThingBoard
        subject={{ kind: 'design.thing', id: '7' }}
        defaults={[
          { id: 'design.thing', widget: 'design.thing', size: '1x1' },
          { id: 'design.reader', widget: 'design.reader', size: '1x1' },
        ]}
      />,
    );
    expect(await screen.findByText('Thing about design.thing 7, person none')).toBeVisible();
    expect(screen.getByText('Reader about design.thing 7, person none')).toBeVisible();
  });

  it("hands the subject to the gallery's and the editor's pictures", async () => {
    renderUi(
      <ThingBoard
        subject={{ kind: 'design.thing', id: '7' }}
        defaults={[{ id: 'design.thing', widget: 'design.thing', size: '1x1' }]}
      />,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await pickTile('Thing');
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Thing' }));
    const editor = await screen.findByRole('dialog', { name: 'Set up a tile: The thing' });
    expect(within(editor).getByText('Thing about design.thing 7, person none')).toBeInTheDocument();
    expect(within(editor).getByText('Setting about design.thing 7, person none')).toBeVisible();
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    expect(
      within(gallery).getByText('Reader about design.thing 7, person none'),
    ).toBeInTheDocument();
  });

  it("draws one person's board as before", async () => {
    renderUi(
      <ThingBoard
        personId={3}
        defaults={[{ id: 'design.reader', widget: 'design.reader', size: '1x1' }]}
      />,
    );
    expect(await screen.findByText('Reader about person 3, person 3')).toBeVisible();
  });

  it("offers a personal widget only on a person's board", async () => {
    const first = renderUi(<ThingBoard subject={{ kind: 'person', id: '3' }} />);
    expect(await offered()).toContain('Put Mine on this page');
    first.unmount();

    resetBoards();
    const second = renderUi(<ThingBoard personId={3} />);
    expect(await offered()).toContain('Put Mine on this page');
    second.unmount();

    resetBoards();
    const third = renderUi(<ThingBoard />);
    expect(await offered()).not.toContain('Put Mine on this page');
    third.unmount();

    resetBoards();
    renderUi(<ThingBoard subject={{ kind: 'design.thing', id: '7' }} />);
    expect(await offered()).not.toContain('Put Mine on this page');
  });

  it('offers a widget for one kind of thing only on a board for one', async () => {
    const first = renderUi(<ThingBoard subject={{ kind: 'design.thing', id: '7' }} />);
    expect(await offered()).toEqual(['Put Reader on this page', 'Put The thing on this page']);
    first.unmount();

    resetBoards();
    const second = renderUi(<ThingBoard />);
    expect(await offered()).toEqual(['Put Reader on this page']);
    second.unmount();

    resetBoards();
    renderUi(<ThingBoard subject={{ kind: 'design.other', id: '7' }} />);
    expect(await offered()).toEqual(['Put Reader on this page']);
  });

  it('refuses a widget that is personal and for another kind', () => {
    expect(() =>
      defineWidget({
        id: 'design.both',
        name: 'Both',
        sizes: ['1x1'],
        isPersonal: true,
        subject: 'design.thing',
        parse: noSettings,
        Component: () => null,
      }),
    ).toThrow(/personal/);
  });
});

describe('What a module imports from the board engine', () => {
  it('has the module settings and the parent question', () => {
    // A module may import only from `@/shared/board`; these are the hooks it needs there.
    expect([useModuleSettings, useSaveModuleSettings, useAskParent]).toEqual([
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
    ]);
  });
});

const note = defineWidget({
  id: 'notes.note',
  name: 'A note',
  sizes: everySize('1x1'),
  isRepeatable: true,
  parse: (raw) => ({ text: typeof raw === 'string' ? raw : '' }),
  Component: ({ settings, size }) => (
    <WidgetTile label="Note">
      <Text>{`Note: ${settings.text} at ${size}`}</Text>
    </WidgetTile>
  ),
});

const notes = defineModule({ id: 'notes', name: 'Notes', widgets: [note] });

interface Served {
  canArrange?: boolean;
  isLocked?: boolean;
  items?: BoardItem[];
  grid?: { across: number; down: number };
}

/**
The server for one board, "sample", and the screen's session; every
`PUT /boards/{key}` it is sent is kept, and the board answers with it after.
*/
function serve({ canArrange = true, isLocked = false, items, grid }: Served = {}) {
  const puts: BoardItem[][] = [];
  let board = {
    key: 'sample',
    isArranged: items !== undefined,
    canArrange,
    isLocked: false,
    items: items ?? [],
    ...(grid && { grid }),
  };
  stubApi({
    'GET /session': () => session({ isLocked }),
    'GET /boards/{key}': () => board,
    'PUT /boards/{key}': ({ body }) => {
      puts.push(body.items);
      board = { ...board, isArranged: true, items: body.items };
      return board;
    },
  });
  return puts;
}

/**
Says, beside the board, whether the server has answered for it yet, and
whether it has said the screen is locked.
*/
function Answered() {
  const layout = useBoardLayout('sample', { defaults });
  const here = useSession();
  return (
    <>
      <Text>{layout.canArrange ? 'The server says yes' : 'Not yet'}</Text>
      {here.data?.isLocked ? <Text>This screen is locked</Text> : null}
    </>
  );
}

function SamplePage({
  suggests,
  isFixed,
  grid,
}: {
  suggests?: readonly Placement[];
  isFixed?: boolean;
  grid?: { across: number; down: number };
}) {
  return (
    <RegistryProvider modules={[notes, sample]}>
      <BoardPage
        board="sample"
        title="Sample"
        defaults={defaults}
        {...(suggests && { suggests })}
        {...(isFixed !== undefined && { isFixed })}
        {...(grid && { grid })}
      />
      <Answered />
    </RegistryProvider>
  );
}

const square = () => screen.queryByRole('button', { name: 'Add a widget' });

const openGallery = async () => {
  await userEvent.click(await screen.findByRole('button', { name: 'Add a widget' }));
  return screen.findByRole('dialog', { name: 'Add a tile' });
};

const suggested = (gallery: HTMLElement) =>
  within(gallery).queryByRole('heading', { name: 'Suggested for this page' });

const bigNote: Placement = {
  id: 'notes.note:bins',
  widget: 'notes.note',
  size: '2x1',
  settings: 'Bins out',
};

const tom: Placement = {
  id: 'sample.pet:Tom',
  widget: 'sample.pet',
  size: '1x1',
  settings: 'Tom',
};

const rex: Placement = {
  id: 'sample.pet:Rex',
  widget: 'sample.pet',
  size: '1x1',
  settings: 'Rex',
};

const sign = defineWidget({
  id: 'signs.sign',
  name: 'A sign',
  sizes: everySize('1x1'),
  isRepeatable: true,
  ...fieldSettings<{ words: string }>({
    defaults: { words: '' },
    fields: [{ kind: 'text', key: 'words', label: 'Words', isRequired: true }],
  }),
  Component: ({ settings }) => (
    <WidgetTile label="Sign">
      <Text>{`Sign: ${settings.words}`}</Text>
    </WidgetTile>
  ),
});

const signs = defineModule({ id: 'signs', name: 'Signs', widgets: [sign] });

function SignPage() {
  return (
    <RegistryProvider modules={[signs, sample]}>
      <BoardPage board="sample" title="Sample" defaults={defaults} />
    </RegistryProvider>
  );
}

describe('A tile a parent fills in, put on from the gallery', () => {
  it.each([
    { name: 'put on with its settings once saved', isSaved: true, writes: 1 },
    { name: 'never put on when closed unsaved', isSaved: false, writes: 0 },
  ])('asks for its settings at once and is $name', async ({ isSaved, writes }) => {
    const puts = serve();
    renderUi(<SignPage />);
    const gallery = await openGallery();
    await userEvent.click(within(gallery).getByRole('button', { name: 'Put A sign on this page' }));
    const editor = await screen.findByRole('dialog', { name: 'Set up a tile: A sign' });
    if (isSaved) {
      await userEvent.type(within(editor).getByRole('textbox', { name: 'Words' }), 'Shoes off');
      await userEvent.click(within(editor).getByRole('button', { name: 'Save' }));
      expect(await screen.findByText('Sign: Shoes off')).toBeVisible();
    } else {
      await userEvent.click(within(editor).getByRole('button', { name: 'Close' }));
    }
    await waitFor(() => {
      expect(
        screen.queryByRole('dialog', { name: 'Set up a tile: A sign' }),
      ).not.toBeInTheDocument();
    });
    // One write, with the settings in it, or none at all.
    expect(puts).toHaveLength(writes);
    if (isSaved) {
      expect(puts[0]?.at(-1)).toMatchObject({
        widget: 'signs.sign',
        settings: { words: 'Shoes off' },
      });
    } else {
      expect(screen.queryByText(/^Sign:/)).not.toBeInTheDocument();
    }
    // Arranging was never turned on.
    expect(screen.getByRole('button', { name: 'Arrange' })).toBeVisible();
  });

  it('asks for its settings when put on from the Arrange bar too, and says so', async () => {
    const puts = serve();
    renderUi(<SignPage />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    await userEvent.click(within(gallery).getByRole('button', { name: 'Put A sign on this page' }));
    const editor = await screen.findByRole('dialog', { name: 'Set up a tile: A sign' });
    expect(puts).toHaveLength(0);
    await userEvent.type(within(editor).getByRole('textbox', { name: 'Words' }), 'Shoes off');
    await userEvent.click(within(editor).getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Sign: Shoes off')).toBeVisible();
    expect(screen.getByText('Added to this page')).toBeInTheDocument();
  });

  it('shows a tile with nothing to fill in where it went, and says so', async () => {
    serve();
    const scrolled: Element[] = [];
    const scrollIntoView = vi
      .spyOn(Element.prototype, 'scrollIntoView')
      .mockImplementation(function (this: Element) {
        scrolled.push(this);
      });
    renderUi(<SamplePage />);
    const gallery = await openGallery();
    await userEvent.click(within(gallery).getByRole('button', { name: 'Put Tom on this page' }));
    expect(await screen.findByText('Added to this page')).toBeInTheDocument();
    await waitFor(() => {
      expect(scrolled.some((each) => each.textContent.includes('Feed Tom'))).toBe(true);
    });
    scrollIntoView.mockRestore();
  });
});

describe('The "Add a widget" square', () => {
  it('shows whoever may arrange the square after the last tile, without arranging', async () => {
    serve();
    renderUi(<SamplePage />);
    const add = await screen.findByRole('button', { name: 'Add a widget' });
    expect(add).toBeVisible();
    expect(add).toHaveTextContent('Add a widget');
    // After the last tile the board draws, in the same grid.
    const last = screen.getByText('Feed Rex');
    expect(last.compareDocumentPosition(add) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
  });

  it('opens the gallery from the square and adds what is picked', async () => {
    const puts = serve();
    renderUi(<SamplePage />);
    const gallery = await openGallery();
    await userEvent.click(within(gallery).getByRole('button', { name: 'Put Tom on this page' }));
    expect(await screen.findByText('Feed Tom')).toBeVisible();
    await waitFor(() => {
      expect(puts).toHaveLength(1);
    });
    expect(puts[0]?.map(({ id }) => id)).toEqual([
      'sample.clock',
      'sample.pet:Rex',
      'sample.pet:Gone',
      'other.thing',
      'sample.pet:Tom',
    ]);
    // Arranging was never turned on.
    expect(screen.getByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
  });

  it('puts suggestions first, with their settings', async () => {
    const puts = serve();
    renderUi(<SamplePage suggests={[bigNote, tom]} />);
    const gallery = await openGallery();
    const groups = within(gallery).getAllByRole('heading', { level: 4 });
    expect(groups.map((each) => each.textContent)).toEqual([
      'Suggested for this page2',
      'Notes1',
      'Sample1',
    ]);
    const first = suggested(gallery)?.parentElement;
    if (!first) throw new Error('no suggested group');
    expect(
      within(first)
        .getAllByRole('button', { name: /^Add the suggested / })
        .map((each) => each.getAttribute('aria-label')),
    ).toEqual(['Add the suggested A note', 'Add the suggested Tom']);
    // The same widget under its module is a different button.
    expect(within(gallery).getByRole('button', { name: 'Put A note on this page' })).toBeVisible();
    // The picture is the tile as suggested.
    expect(within(first).getByText('Note: Bins out at 2x1')).toBeInTheDocument();
    await userEvent.click(within(first).getByRole('button', { name: 'Add the suggested A note' }));
    expect(await screen.findByText('Note: Bins out at 2x1')).toBeVisible();
    await waitFor(() => {
      expect(puts).toHaveLength(1);
    });
    expect(puts[0]?.at(-1)).toEqual({
      id: 'notes.note:bins',
      widget: 'notes.note',
      size: '2x1',
      settings: 'Bins out',
    });
  });

  it('leaves out a suggestion that is already on the board', async () => {
    serve();
    renderUi(<SamplePage suggests={[rex, tom]} />);
    const gallery = await openGallery();
    const first = suggested(gallery)?.parentElement;
    if (!first) throw new Error('no suggested group');
    expect(
      within(first)
        .getAllByRole('button', { name: /^Add the suggested / })
        .map((each) => each.getAttribute('aria-label')),
    ).toEqual(['Add the suggested Tom']);
    await userEvent.click(within(first).getByRole('button', { name: 'Add the suggested Tom' }));
    expect(await screen.findByText('Feed Tom')).toBeVisible();

    // With every suggestion on the board, the group is gone.
    const again = await openGallery();
    expect(within(again).getByRole('heading', { name: 'Notes' })).toBeVisible();
    expect(suggested(again)).not.toBeInTheDocument();
  });

  it('shows no square to someone who may not arrange the board', async () => {
    // Whatever the session, the board's answer is what counts.
    serve({ canArrange: false, items: [{ ...tom }] });
    renderUi(<SampleBoard />);
    // Tom is the stored arrangement: once he is drawn, the board's answer is in.
    expect(await screen.findByText('Feed Tom')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    expect(square()).not.toBeInTheDocument();
    expect(screen.queryByText('Add a widget')).not.toBeInTheDocument();
    expect(labels()).toEqual(['Feed Tom']);
  });

  it('shows no tile and no square until the server has said', async () => {
    serve();
    const answer = fetch;
    const gate: { open?: () => void } = {};
    const held = new Promise<void>((resolve) => {
      gate.open = resolve;
    });
    vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = input instanceof Request ? input.url : String(input);
      if (url.includes('/boards/')) await held;
      return answer(input, init);
    });
    renderUi(<SamplePage />);
    // The board is on its way: its tiles are held, and so is the square.
    expect(await screen.findByText('Not yet')).toBeVisible();
    expect(screen.queryByText('Feed Rex')).toBeNull();
    expect(square()).not.toBeInTheDocument();
    gate.open?.();
    expect(await screen.findByText('Feed Rex')).toBeVisible();
    expect(await screen.findByRole('button', { name: 'Add a widget' })).toBeVisible();
  });

  it('shows no square on a full grid', async () => {
    const full: BoardItem[] = [
      boardItem({ id: 'notes.note:1', widget: 'notes.note', size: '4x2', settings: 'Full' }),
    ];
    serve({ items: full, grid: { across: 4, down: 2 } });
    const first = renderUi(<SamplePage />);
    expect(await screen.findByText('Note: Full at 4x2')).toBeVisible();
    await screen.findByText('The server says yes');
    expect(screen.getByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(square()).not.toBeInTheDocument();
    first.unmount();

    // One row less, and there is room for it.
    resetBoards();
    serve({
      items: [
        boardItem({ id: 'notes.note:1', widget: 'notes.note', size: '3x2', settings: 'Full' }),
      ],
      grid: { across: 4, down: 2 },
    });
    renderUi(<SamplePage />);
    expect(await screen.findByText('Note: Full at 3x2')).toBeVisible();
    expect(await screen.findByRole('button', { name: 'Add a widget' })).toBeVisible();
  });

  it('shows no square on a locked screen', async () => {
    serve({ isLocked: true });
    renderUi(<SamplePage />);
    await screen.findByText('The server says yes');
    await screen.findByText('This screen is locked');
    // Arrange is there for a parent who taps in; the square that invites a change is not.
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(square()).not.toBeInTheDocument();
  });

  it('shows no square and no Arrange on a fixed board, and no square on one that follows its data', async () => {
    serve();
    const first = renderUi(<SamplePage isFixed />);
    await screen.findByText('The server says yes');
    expect(screen.getByText('Feed Rex')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    expect(square()).not.toBeInTheDocument();
    first.unmount();

    resetBoards();
    serve();
    renderUi(<SampleBoard follows={[tom]} />);
    // Arrange is there: the server has said yes. The square is not.
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(square()).not.toBeInTheDocument();
  });

  it('shows the square and the plain gallery with no suggestions', async () => {
    serve();
    renderUi(<SamplePage />);
    const gallery = await openGallery();
    expect(suggested(gallery)).not.toBeInTheDocument();
    expect(
      within(gallery)
        .getAllByRole('heading', { level: 4 })
        .map((each) => each.textContent),
    ).toEqual(['Notes1', 'Sample1']);
    expect(within(gallery).getByRole('button', { name: 'Put Tom on this page' })).toBeVisible();
  });

  it('counts what each kind holds, folds a kind and narrows by name', async () => {
    serve();
    renderUi(<SamplePage />);
    const gallery = await openGallery();
    const kinds = within(gallery).getByRole('group', { name: 'What kind of tile' });
    const buttons = within(kinds).getAllByRole('button');
    expect(buttons.map((each) => each.textContent)).toEqual(['Everything2', 'Notes1', 'Sample1']);
    expect(within(kinds).getByRole('button', { name: 'Everything' })).toHaveAccessibleDescription(
      '2',
    );
    expect(within(kinds).getByRole('button', { name: 'Notes' })).toHaveAccessibleDescription('1');
    const fold = within(within(gallery).getByRole('heading', { name: 'Sample' })).getByRole(
      'button',
    );
    expect(fold).toHaveAttribute('aria-expanded', 'true');
    await userEvent.click(fold);
    expect(fold).toHaveAttribute('aria-expanded', 'false');
    expect(
      within(gallery).queryByRole('button', { name: 'Put Tom on this page' }),
    ).not.toBeInTheDocument();
    const search = within(gallery).getByRole('searchbox', { name: 'Search tiles' });
    await userEvent.type(search, 'TOM');
    expect(
      within(gallery)
        .getAllByRole('heading', { level: 4 })
        .map((each) => each.textContent),
    ).toEqual(['Sample1']);
    expect(within(gallery).getByRole('button', { name: 'Put Tom on this page' })).toBeVisible();
    await userEvent.type(search, 'xyz');
    expect(within(gallery).getByText('No tile is called that.')).toBeVisible();
    expect(within(gallery).queryAllByRole('heading', { level: 4 })).toEqual([]);
  });
});
