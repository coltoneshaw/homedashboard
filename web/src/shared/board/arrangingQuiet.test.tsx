import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState, useSyncExternalStore } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import { Notice, Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { board } from '@/test/wireFixtures';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget, noSettings } from './widget';
import type { Placement } from './widget';
import { WidgetTile } from './WidgetTile';

/*
A widget that draws no Tile while its answer is not in (the state of twenty tiles
while they wait, fail or are locked): the board draws the pick around it only
while arranging, and with Arrange off the tree is the widget's own.
*/
type Quiet = 'waiting' | 'down' | 'ready';
const shelfState: { value: Quiet } = { value: 'waiting' };
const listeners = new Set<() => void>();
function setQuiet(next: Quiet) {
  shelfState.value = next;
  for (const listener of listeners) listener();
}

const shelf = defineWidget({
  id: 'test.shelf',
  name: 'The shelf',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  Component: () => {
    const state = useSyncExternalStore(
      (listener) => {
        listeners.add(listener);
        return () => {
          listeners.delete(listener);
        };
      },
      () => shelfState.value,
    );
    if (state === 'waiting') return <Notice kind="waiting" title="Loading the shelf" />;
    if (state === 'down') return <Notice kind="error" title="The shelf did not load" />;
    return (
      <WidgetTile label="Shelf">
        <Text>Books on the shelf</Text>
      </WidgetTile>
    );
  },
});

const lamp = defineWidget({
  id: 'test.lamp',
  name: 'The lamp',
  sizes: ['1x1'],
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Lamp">
      <Text>Lamp is on</Text>
    </WidgetTile>
  ),
});

const sample = defineModule({ id: 'test', name: 'Test', widgets: [shelf, lamp] });

const tiles: readonly Placement[] = [
  { id: 'test.shelf', widget: 'test.shelf', size: '1x1' },
  { id: 'test.lamp', widget: 'test.lamp', size: '1x1' },
];

function Wall() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('test', { defaults: tiles });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

const order = () =>
  screen.getAllByText(/^(Lamp is on|Books on the shelf|Loading the shelf|The shelf did not load)$/);

beforeEach(() => {
  shelfState.value = 'waiting';
  let kept = board({ key: 'test', canArrange: true });
  stubApi({
    'GET /boards/{key}': () => kept,
    'PUT /boards/{key}': ({ body }) => {
      kept = { ...kept, ...body, isArranged: true };
      return kept;
    },
  });
});

describe.each(['waiting', 'down'] as const)('a tile that draws nothing while it is %s', (state) => {
  beforeEach(() => {
    shelfState.value = state;
  });

  it('is the widget’s own tree with Arrange off: no Tile of the board’s', async () => {
    const { container } = renderUi(<Wall />);
    await screen.findByRole('button', { name: 'Arrange' });
    // Only the lamp draws a tile.
    expect(container.querySelectorAll('[data-tile]')).toHaveLength(1);
    expect(screen.queryByRole('button', { name: 'The shelf' })).toBeNull();
  });

  it('is picked, sized, moved and taken off while arranging', async () => {
    const { container } = renderUi(<Wall />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(container.querySelectorAll('[data-tile]')).toHaveLength(2);
    expect(container.querySelector(':scope [data-tile] [data-tile]')).toBeNull();
    const pick = screen.getByRole('button', { name: 'The shelf' });
    await userEvent.click(pick);
    expect(screen.getByRole('button', { name: 'The shelf' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await userEvent.click(screen.getByRole('button', { name: 'Make The shelf bigger' }));
    expect(screen.getByText('2 × 1')).toBeVisible();
    screen.getByRole('button', { name: 'The shelf' }).focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(
      [...container.querySelectorAll('[data-pick]')].map((each) => each.getAttribute('aria-label')),
    ).toEqual(['Lamp', 'The shelf']);
    await userEvent.click(screen.getByRole('button', { name: 'Take The shelf off this page' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Take it off' }));
    expect(screen.queryByRole('button', { name: 'The shelf' })).toBeNull();
  });

  it('puts the board’s tile away once Arrange is done', async () => {
    const { container } = renderUi(<Wall />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(container.querySelectorAll('[data-tile]')).toHaveLength(1);
  });
});

describe('a tile that gets its answer while arranging', () => {
  it('swaps in place and stays picked, with no Tile inside a Tile', async () => {
    const { container } = renderUi(<Wall />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'The shelf' }));
    act(() => {
      setQuiet('ready');
    });
    expect(await screen.findByText('Books on the shelf')).toBeVisible();
    expect(container.querySelector(':scope [data-tile] [data-tile]')).toBeNull();
    expect(container.querySelectorAll('[data-pick]')).toHaveLength(2);
    expect(screen.getByRole('button', { name: 'Shelf' })).toHaveAttribute('aria-pressed', 'true');
    expect(order().map((each) => each.textContent)).toEqual(['Books on the shelf', 'Lamp is on']);
  });

  it('is a Tile of the board’s again if the answer is lost while arranging', async () => {
    shelfState.value = 'ready';
    const { container } = renderUi(<Wall />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    expect(container.querySelectorAll('[data-pick]')).toHaveLength(2);
    act(() => {
      setQuiet('down');
    });
    expect(await screen.findByText('The shelf did not load')).toBeVisible();
    expect(container.querySelectorAll('[data-pick]')).toHaveLength(2);
    expect(container.querySelector(':scope [data-tile] [data-tile]')).toBeNull();
  });
});
