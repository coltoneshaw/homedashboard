import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import type { BoardItem } from '@/lib/wire';
import { useAskParent, useModuleSettings, useSaveModuleSettings } from '@/shared/board';
import type { BoardSubject } from '@/shared/board';
import { Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { resetBoards, useBoardLayout } from './boardStore';
import { useFrame } from './frame';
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
  useChoices: () => pets.map((name) => ({ id: `sample.pet:${name}`, label: name, settings: name })),
  Component: ({ settings }) => (
    <WidgetTile label={settings.name}>
      <Text>{`Feed ${settings.name}`}</Text>
    </WidgetTile>
  ),
});

const sample = defineModule({ id: 'sample', name: 'Sample', widgets: [clock, pet] });

const defaults: readonly Placement[] = [
  { id: 'sample.clock', widget: 'sample.clock', size: '1x1' },
  { id: 'sample.pet:Rex', widget: 'sample.pet', size: '1x1', settings: 'Rex' },
  { id: 'sample.pet:Gone', widget: 'sample.pet', size: '1x1', settings: 'Gone' },
  { id: 'other.thing', widget: 'other.thing', size: '1x1' },
];

function SampleBoard({ follows }: { follows?: readonly Placement[] }) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('sample', { defaults, ...(follows && { follows }) });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

const labels = () => screen.getAllByText(/^(Clock at|Feed )/).map((each) => each.textContent);

describe('Board', () => {
  beforeEach(() => {
    resetBoards();
  });

  it('draws each tile with its widget, in the shape the layout gives it', () => {
    renderUi(<SampleBoard />);
    expect(labels()).toEqual(['Clock at 1x1', 'Feed Rex']);
  });

  it('leaves off a tile whose choice has gone or whose module is not there', () => {
    renderUi(<SampleBoard />);
    expect(screen.queryByText('Feed Gone')).not.toBeInTheDocument();
    expect(screen.queryByText('Feed nobody')).not.toBeInTheDocument();
  });

  it('shows no arranging controls until a parent arranges', () => {
    renderUi(<SampleBoard />);
    expect(screen.queryByRole('button', { name: 'Move Rex earlier' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Add a tile' })).not.toBeInTheDocument();
  });

  it('moves, removes and puts back tiles while arranging', async () => {
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Move Rex earlier' }));
    expect(labels()).toEqual(['Feed Rex', 'Clock at 1x1']);
    await userEvent.click(screen.getByRole('button', { name: 'Take Clock off this page' }));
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
  });

  it('keeps exactly the tiles a following board is told to show', async () => {
    const follows: readonly Placement[] = [
      { id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' },
      { id: 'sample.pet:Rex', widget: 'sample.pet', size: '1x1', settings: 'Rex' },
    ];
    renderUi(<SampleBoard follows={follows} />);
    // Rex was already in the stored layout, so he keeps his place; Tom joins after.
    expect(labels()).toEqual(['Feed Rex', 'Feed Tom']);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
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
      grid: { across: 7, down: 3 },
      items: [
        { id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' },
        { id: 'sample.clock', widget: 'sample.clock', size: '2x1' },
        { id: 'sample.old', widget: 'sample.clock', size: '9x9' },
      ],
    };
    stubApi({
      'GET /boards/{key}': () => arranged,
      'PUT /boards/{key}': () => {
        saved.push('put');
        arranged = { ...arranged, items: arranged.items.slice(0, 2).toReversed() };
        return arranged;
      },
    });
    renderUi(<SampleBoard />);
    // The shape this build does not know is left off; the rest is as saved.
    expect(await screen.findByText('Clock at 2x1')).toBeVisible();
    expect(labels()).toEqual(['Feed Tom', 'Clock at 2x1']);

    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    // The grid it was put on comes back with it.
    expect(
      screen.getByRole('button', { name: 'Size of the grid: 7 across, 3 down' }),
    ).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Move Clock earlier' }));
    expect(labels()).toEqual(['Clock at 2x1', 'Feed Tom']);
    await waitFor(() => {
      expect(saved).toHaveLength(1);
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('keeps a change on this screen and says so when it cannot be saved', async () => {
    stubApi({
      'GET /boards/{key}': () => ({
        key: 'sample',
        isArranged: false,
        items: [],
        canArrange: true,
      }),
      'PUT /boards/{key}': () => refuse(403, 'Needs a parent.'),
    });
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Move Rex earlier' }));
    expect(labels()).toEqual(['Feed Rex', 'Clock at 1x1']);
    expect(await screen.findByRole('alert')).toHaveTextContent('Needs a parent.');
  });

  it('offers arranging only to someone the server says may arrange the board', async () => {
    let canArrange = false;
    stubApi({
      'GET /boards/{key}': () => ({ key: 'sample', isArranged: false, items: [], canArrange }),
    });
    const first = renderUi(<SampleBoard />);
    // The tiles are there for everyone; the way to move them is not.
    expect(await screen.findByText('Feed Rex')).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('button', { name: /^Move / })).not.toBeInTheDocument();
    first.unmount();

    canArrange = true;
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(screen.getByRole('button', { name: 'Move Rex earlier' })).toBeVisible();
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
  beforeEach(() => {
    resetBoards();
  });

  it('draws a kept tile on a board nobody has arranged', () => {
    renderUi(<KeptBoard />);
    expect(labels()).toEqual(['Clock at 1x1', 'Feed Rex', 'Feed Tom']);
  });

  it('puts a kept tile first on a stored arrangement that lacks it', async () => {
    const puts: unknown[] = [];
    stubApi({
      'GET /boards/{key}': () => ({
        key: 'sample',
        isArranged: true,
        canArrange: true,
        items: [{ id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' }],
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
    expect(labels()).toEqual(['Clock at 1x1', 'Feed Tom']);
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
    expect(puts).toEqual([]);
  });

  it('still draws the kept tile when every other tile is removed', async () => {
    renderUi(<KeptBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Take Rex off this page' }));
    await userEvent.click(screen.getByRole('button', { name: 'Take Tom off this page' }));
    expect(labels()).toEqual(['Clock at 1x1']);
  });

  it("stores a kept tile's place and shape", async () => {
    let arranged = { key: 'sample', isArranged: false, canArrange: true, items: [] as BoardItem[] };
    stubApi({
      'GET /boards/{key}': () => arranged,
      'PUT /boards/{key}': ({ body }) => {
        arranged = { ...arranged, isArranged: true, items: body.items };
        return arranged;
      },
    });
    const first = renderUi(<KeptBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Move Clock later' }));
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
    expect(screen.getByRole('button', { name: 'Move Clock later' })).toBeVisible();
    expect(
      screen.queryByRole('button', { name: 'Take Clock off this page' }),
    ).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Take Rex off this page' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Take Tom off this page' })).toBeVisible();
  });

  it('keeps exactly the tiles a following board is told to show, whatever it keeps', async () => {
    const follows: readonly Placement[] = [
      { id: 'sample.pet:Tom', widget: 'sample.pet', size: '1x1', settings: 'Tom' },
      { id: 'sample.pet:Rex', widget: 'sample.pet', size: '1x1', settings: 'Rex' },
    ];
    renderUi(<KeptBoard follows={follows} />);
    // As on a following board with nothing kept: Rex keeps his place, Tom joins after.
    expect(labels()).toEqual(['Feed Rex', 'Feed Tom']);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(
      screen.queryByRole('button', { name: 'Take Rex off this page' }),
    ).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    expect(await screen.findByText(/nothing can be added by hand/)).toBeVisible();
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
  beforeEach(() => {
    resetBoards();
  });

  it("hands the board's subject to every tile", () => {
    renderUi(
      <ThingBoard
        subject={{ kind: 'design.thing', id: '7' }}
        defaults={[
          { id: 'design.thing', widget: 'design.thing', size: '1x1' },
          { id: 'design.reader', widget: 'design.reader', size: '1x1' },
        ]}
      />,
    );
    expect(screen.getByText('Thing about design.thing 7, person none')).toBeVisible();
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

  it("draws one person's board as before", () => {
    renderUi(
      <ThingBoard
        personId={3}
        defaults={[{ id: 'design.reader', widget: 'design.reader', size: '1x1' }]}
      />,
    );
    expect(screen.getByText('Reader about person 3, person 3')).toBeVisible();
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
