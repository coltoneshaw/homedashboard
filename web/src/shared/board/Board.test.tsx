import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import { Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { resetBoards, useBoardLayout } from './boardStore';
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

const sampleClock = defineWidget({
  id: 'sample.sampleClock',
  name: 'A sample clock',
  sizes: ['1x1'],
  parse: noSettings,
  isSample: true,
  Component: () => (
    <WidgetTile label="Sample clock">
      <Text>Last line</Text>
    </WidgetTile>
  ),
});

const sample = defineModule({
  id: 'sample',
  name: 'Sample',
  widgets: [clock, pet],
});

const sampleOnly = defineModule({ id: 'sample', name: 'Sample', widgets: [sampleClock] });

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

function SampleBoard({ follows }: { follows?: readonly Placement[] }) {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('sample', {
    defaults,
    ...(follows && { follows }),
  });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

const labels = () => screen.getAllByText(/^(Clock at|Feed )/).map((each) => each.textContent);

function OneSample() {
  const layout = useBoardLayout('sample', {
    defaults: [{ id: 'sample.sampleClock', widget: 'sample.sampleClock', size: '1x1' }],
  });
  return (
    <RegistryProvider modules={[sampleOnly]}>
      <Board layout={layout} isArranging={false} />
    </RegistryProvider>
  );
}

describe('Board', () => {
  it("gives a sample tile's note its own row, not a place over the tile", () => {
    resetBoards();
    renderUi(<OneSample />);
    const tile = screen.getByTestId('sample-tile');
    const note = screen.getByTestId('sample-note');
    expect(tile).toContainElement(screen.getByText('Last line'));
    expect(tile).not.toContainElement(note);
    expect(tile.parentElement).toBe(note.parentElement);
    expect(tile.compareDocumentPosition(note) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(within(note).getByText('This is sample content')).toBeInTheDocument();
  });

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
    expect(
      screen.getByRole('button', {
        name: 'Size of the grid: 7 across, 3 down',
      }),
    ).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Move Clock earlier' }));
    expect(labels()).toEqual(['Clock at 2x1', 'Feed Tom']);
    await waitFor(() => {
      expect(saved).toHaveLength(1);
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('saves the times of a tile and of the whole view', async () => {
    const saved: unknown[] = [];
    stubApi({
      'GET /boards/{key}': () => ({
        key: 'sample',
        isArranged: true,
        canArrange: true,
        items: [
          { id: 'sample.clock', widget: 'sample.clock', size: '1x1' },
          {
            id: 'sample.pet:Tom',
            widget: 'sample.pet',
            size: '1x1',
            settings: 'Tom',
          },
        ],
      }),
      'PUT /boards/{key}': ({ body }) => {
        saved.push(body);
        return {
          key: 'sample',
          isArranged: true,
          canArrange: true,
          items: body.items,
        };
      },
    });
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));

    await userEvent.click(screen.getByRole('button', { name: 'When Clock shows' }));
    await userEvent.click(screen.getByRole('button', { name: 'Only at set times' }));
    fireEvent.pointerDown(screen.getByRole('button', { name: 'Mon 6:00' }));
    fireEvent.pointerUp(screen.getByRole('button', { name: 'Mon 6:00' }));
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

    await userEvent.click(screen.getByRole('button', { name: 'When this view shows: always' }));
    await userEvent.click(screen.getByRole('button', { name: 'Only at set times' }));
    fireEvent.pointerDown(screen.getByRole('button', { name: 'Tue 7:00' }));
    fireEvent.pointerUp(screen.getByRole('button', { name: 'Tue 7:00' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(saved).toHaveLength(2);
    });
    expect(saved[1]).toMatchObject({
      schedule: { hours: [0, 128, 0, 0, 0, 0, 0] },
    });
  });

  it('names each tile by what it shows in the picker and the list of what is scheduled', async () => {
    const timed = { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' };
    stubApi({
      'GET /boards/{key}': () => ({
        key: 'sample',
        isArranged: true,
        canArrange: true,
        items: [
          { id: 'sample.clock', widget: 'sample.clock', size: '1x1' },
          {
            id: 'sample.pet:Tom',
            widget: 'sample.pet',
            size: '1x1',
            settings: 'Tom',
            schedule: timed,
          },
          {
            id: 'sample.pet:Rex',
            widget: 'sample.pet',
            size: '1x1',
            settings: 'Rex',
          },
        ],
      }),
    });
    renderUi(<SampleBoard />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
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
      'GET /boards/{key}': () => ({
        key: 'sample',
        isArranged: false,
        items: [],
        canArrange,
      }),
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
