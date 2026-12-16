import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import { Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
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
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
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
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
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

    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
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
      'GET /boards/{key}': () => ({ key: 'sample', isArranged: false, items: [] }),
      'PUT /boards/{key}': () => refuse(403, 'Needs a parent.'),
    });
    renderUi(<SampleBoard />);
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Move Rex earlier' }));
    expect(labels()).toEqual(['Feed Rex', 'Clock at 1x1']);
    expect(await screen.findByRole('alert')).toHaveTextContent('Needs a parent.');
  });

  it('asks for a parent PIN before arranging on an enrolled wall', async () => {
    const tried: string[] = [];
    const wall = session({ kind: 'device', canAdmin: false });
    stubApi({
      'GET /session': () => wall,
      'POST /session/pin': ({ body }) => {
        // The PIN is all that is sent, with a word that only a parent will do.
        expect(body).toEqual({ pin: expect.any(String) as string, parentOnly: true });
        tried.push('pin');
        if (tried.length === 1) {
          return refuse(401, 'Wrong PIN. 4 tries left.');
        }
        return tried.length === 2
          ? refuse(403, "That is not a parent's PIN.")
          : session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
      },
    });
    renderUi(<SampleBoard />);
    // Wait until the screen knows it is a wall.
    await waitFor(async () => {
      await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
      expect(screen.getByRole('dialog')).toBeVisible();
    });
    const gate = screen.getByRole('dialog');
    // Nobody is asked who they are: the PIN says it.
    const tap = async (pin: string) => {
      for (const digit of pin) {
        await userEvent.click(within(gate).getByRole('button', { name: digit }));
      }
    };
    await tap('9999');
    expect(await within(gate).findByRole('alert')).toHaveTextContent('Wrong PIN. 4 tries left.');
    // A child's own PIN is a right one, and still does not let them in.
    await tap('2468');
    expect(await within(gate).findByRole('alert')).toHaveTextContent("That is not a parent's PIN.");
    expect(screen.getByRole('button', { name: 'Arrange' })).toBeVisible();
    await tap('1234');
    expect(await screen.findByRole('button', { name: 'Done arranging' })).toBeVisible();
    expect(tried).toHaveLength(3);
  });
});
