import { readFileSync } from 'node:fs';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { FIT_QUERY, Text } from '@/shared/ds';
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

// Sizes listed out of order on purpose: the steps go smallest to biggest whatever the list says.
const clock = defineWidget({
  id: 'test.clock',
  name: 'The clock',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  Component: ({ size }) => (
    <WidgetTile label="Clock">
      <Text>{`Clock at ${size}`}</Text>
    </WidgetTile>
  ),
});

const pet = defineWidget({
  id: 'test.pet',
  name: 'A pet',
  sizes: ['1x1'],
  isRepeatable: true,
  parse: (raw) => ({ name: typeof raw === 'string' ? raw : 'nobody' }),
  Component: ({ settings }) => (
    <WidgetTile label={settings.name}>
      <Text>{`Feed ${settings.name}`}</Text>
    </WidgetTile>
  ),
});

const spare = defineWidget({
  id: 'test.spare',
  name: 'A spare',
  sizes: ['1x1'],
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Spare">
      <Text>Spare</Text>
    </WidgetTile>
  ),
});

const placed = defineWidget({
  id: 'test.placed',
  name: 'A placed one',
  sizes: ['1x1'],
  isPlacedByModule: true,
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Placed">
      <Text>Placed</Text>
    </WidgetTile>
  ),
});

const sample = defineModule({ id: 'test', name: 'Test', widgets: [clock, pet, spare, placed] });

const tiles: readonly Placement[] = [
  { id: 'test.clock', widget: 'test.clock', size: '1x1' },
  { id: 'rex', widget: 'test.pet', size: '1x1', settings: 'Rex' },
  { id: 'tom', widget: 'test.pet', size: '1x1', settings: 'Tom' },
];

function Wall() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('test', { defaults: tiles });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
      {/* The screen's dock, whose place the arrange bar takes. */}
      <div data-dock />
    </RegistryProvider>
  );
}

const order = () => screen.getAllByText(/^(Clock at|Feed )/).map((each) => each.textContent);
const press = (name: string) => screen.getByRole('button', { name });

async function arrange() {
  renderUi(<Wall />);
  await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
}

// The server keeps what it is sent and answers with it after.
beforeEach(() => {
  let kept = board({ key: 'test', canArrange: true });
  stubApi({
    'GET /boards/{key}': () => kept,
    'PUT /boards/{key}': ({ body }) => {
      kept = { ...kept, ...body, isArranged: true };
      return kept;
    },
  });
});

describe('Arranging a board', () => {
  it('trades Arrange for the corner pill, and Done brings it back with the focus', async () => {
    await arrange();
    const pill = screen.getByRole('toolbar', { name: 'Arranging' });
    expect(within(pill).getByRole('button', { name: 'Add a tile' })).toBeVisible();
    expect(within(pill).getByRole('button', { name: 'More' })).toBeVisible();
    expect(within(pill).getByRole('button', { name: 'Done' })).toBeVisible();
    // One way out: the header's Arrange is gone while arranging.
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    await userEvent.click(within(pill).getByRole('button', { name: 'Done' }));
    expect(screen.queryByRole('toolbar', { name: 'Arranging' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Arrange' })).toHaveFocus();
  });

  it('opens nothing by itself', async () => {
    await arrange();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(screen.queryByText('Today')).not.toBeInTheDocument();
    // No tile shows a control until it is picked.
    expect(screen.queryByRole('button', { name: /^Settings for|^Take |^Make / })).toBeNull();
  });

  it.each([
    { picks: ['Rex'], picked: 'Rex' },
    { picks: ['Rex', 'Tom'], picked: 'Tom' },
    { picks: ['Clock', 'Rex', 'Clock'], picked: 'Clock' },
  ])(
    'shows the picked tile controls in the bar, after picking $picks',
    async ({ picks, picked }) => {
      await arrange();
      for (const name of picks) await userEvent.click(press(name));
      for (const name of ['Clock', 'Rex', 'Tom']) {
        const isPicked = name === picked;
        expect(press(name)).toHaveAttribute('aria-pressed', String(isPicked));
        const remove = screen.queryByRole('button', { name: `Take ${name} off this page` });
        if (isPicked) expect(remove).toBeVisible();
        else expect(remove).toBeNull();
      }
      // In the bar, so nothing lies over the tile's own buttons; the tile keeps its resize corner.
      const bar = screen.getByRole('toolbar', { name: 'Arranging' });
      expect(within(bar).getByText(picked)).toBeVisible();
      expect(
        within(bar).getByRole('button', { name: `Take ${picked} off this page` }),
      ).toBeVisible();
    },
  );

  it.each([
    { how: 'a second tap on it', put: async () => userEvent.click(press('Rex')) },
    { how: 'Escape', put: async () => userEvent.keyboard('{Escape}') },
  ])('puts the picked tile down with $how, and stays arranging', async ({ put }) => {
    await arrange();
    await userEvent.click(press('Rex'));
    await put();
    expect(press('Rex')).toHaveAttribute('aria-pressed', 'false');
    expect(screen.queryByRole('button', { name: 'Take Rex off this page' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Done' })).toBeVisible();
  });

  it('leaves arranging on Escape when nothing is picked', async () => {
    await arrange();
    await userEvent.click(press('Rex'));
    await userEvent.keyboard('{Escape}');
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Arrange' })).toBeVisible();
  });

  it.each([
    { name: 'Clock', rest: ['Feed Rex', 'Feed Tom'] },
    { name: 'Tom', rest: ['Clock at 1x1', 'Feed Rex'] },
  ])('takes $name off once the parent says so', async ({ name, rest }) => {
    await arrange();
    await userEvent.click(press(name));
    await userEvent.click(screen.getByRole('button', { name: `Take ${name} off this page` }));
    expect(screen.getByRole('dialog', { name: `Take ${name} off this page?` })).toBeVisible();
    expect(order()).toHaveLength(3);
    await userEvent.click(screen.getByRole('button', { name: 'Take it off' }));
    expect(order()).toEqual(rest);
  });

  it('keeps the tile when the parent says no', async () => {
    await arrange();
    await userEvent.click(press('Clock'));
    await userEvent.click(screen.getByRole('button', { name: 'Take Clock off this page' }));
    await userEvent.click(screen.getByRole('button', { name: 'Keep it' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(order()).toHaveLength(3);
  });

  it.each([
    { steps: [], size: '1 × 1', smaller: false, bigger: true },
    { steps: ['bigger'], size: '2 × 1', smaller: true, bigger: true },
    { steps: ['bigger', 'bigger'], size: '2 × 2', smaller: true, bigger: false },
    { steps: ['bigger', 'bigger', 'smaller'], size: '2 × 1', smaller: true, bigger: true },
  ] as const)(
    'steps the size among those allowed: $steps',
    async ({ steps, size, smaller, bigger }) => {
      await arrange();
      await userEvent.click(press('Clock'));
      for (const step of steps)
        await userEvent.click(screen.getByRole('button', { name: `Make Clock ${step}` }));
      expect(screen.getByText(size)).toBeVisible();
      expect(screen.getByRole('button', { name: 'Make Clock smaller' })).toHaveProperty(
        'disabled',
        !smaller,
      );
      expect(screen.getByRole('button', { name: 'Make Clock bigger' })).toHaveProperty(
        'disabled',
        !bigger,
      );
    },
  );

  it('offers no size steps for a tile with one size', async () => {
    await arrange();
    await userEvent.click(press('Rex'));
    expect(screen.queryByRole('button', { name: 'Make Rex bigger' })).toBeNull();
    expect(screen.queryByRole('img', { name: 'Drag to resize Rex' })).toBeNull();
  });

  it.each([
    { tile: 'Rex', keys: '{ArrowLeft}', order: ['Feed Rex', 'Clock at 1x1', 'Feed Tom'] },
    { tile: 'Rex', keys: '{ArrowUp}', order: ['Feed Rex', 'Clock at 1x1', 'Feed Tom'] },
    { tile: 'Rex', keys: '{ArrowRight}', order: ['Clock at 1x1', 'Feed Tom', 'Feed Rex'] },
    {
      tile: 'Clock',
      keys: '{ArrowDown}{ArrowDown}',
      order: ['Feed Rex', 'Feed Tom', 'Clock at 1x1'],
    },
    { tile: 'Clock', keys: '{ArrowLeft}', order: ['Clock at 1x1', 'Feed Rex', 'Feed Tom'] },
    { tile: 'Clock', keys: '+', order: ['Clock at 2x1', 'Feed Rex', 'Feed Tom'] },
    { tile: 'Clock', keys: '++-', order: ['Clock at 2x1', 'Feed Rex', 'Feed Tom'] },
  ])(
    'moves and sizes the picked tile by keys: $tile $keys',
    async ({ tile, keys, order: next }) => {
      await arrange();
      await userEvent.click(press(tile));
      await userEvent.keyboard(keys);
      expect(order()).toEqual(next);
      // The tile keeps the focus and stays picked, wherever it went.
      await waitFor(() => {
        expect(press(tile)).toHaveFocus();
      });
      expect(press(tile)).toHaveAttribute('aria-pressed', 'true');
    },
  );

  it('says what the keys did', async () => {
    await arrange();
    await userEvent.click(press('Rex'));
    expect(screen.getByRole('status')).toHaveTextContent('Rex picked, place 2 of 3, 1 × 1');
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('status')).toHaveTextContent('Rex moved to place 3 of 3');
  });

  // A grid that cannot tell which cells are free draws no Move here: picking adds no row.
  it('adds no cell when a tile is picked on a board that is not fitted', async () => {
    await arrange();
    await userEvent.click(press('Clock'));
    expect(screen.queryByRole('button', { name: 'Move here' })).toBeNull();
  });

  it('leaves a tile a module places itself out of Add a tile', async () => {
    await arrange();
    await userEvent.click(press('Add a tile'));
    expect(await screen.findByText('A spare')).toBeVisible();
    expect(screen.queryByText('A placed one')).toBeNull();
  });

  it('opens the schedule only from More', async () => {
    await arrange();
    expect(
      screen.queryByRole('dialog', { name: 'When should this show?' }),
    ).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'More' }));
    const more = await screen.findByRole('menu');
    expect(within(more).getByText('Saved for every screen')).toBeVisible();
    expect(within(more).getByRole('menuitem', { name: 'Grid size: none' })).toBeVisible();
    await userEvent.click(within(more).getByRole('menuitem', { name: 'Schedule' }));
    expect(await screen.findByRole('dialog', { name: 'When should this show?' })).toBeVisible();
  });
});

const read = (path: string) => readFileSync(`${import.meta.dirname}/${path}`, 'utf8');
const tokens = read('../ds/theme/tokens.ts');
const sheets = [
  read('../ds/base/IconButton.module.css'),
  read('ArrangeControls.module.css'),
  read('ArrangePill.module.css'),
];

/**
A number the theme's tokens write: `arrangePx`'s drawn and hit, in pixels at
the 16 pixel root, and the wall's root size as its clamp.
*/
function token(pattern: RegExp): string {
  const found = pattern.exec(tokens)?.[1];
  if (found === undefined) throw new Error(`no ${pattern.source} in the tokens`);
  return found;
}
const drawnPx = Number(token(/arrangePx = \{ drawn: (\d+)/));
const hitPx = Number(token(/arrangePx = \{[^}]*hit: (\d+)/));

/**
The wall's root size at a window width: the clamp in `rootFontSize`.
*/
function rootAt(width: number): number {
  const [, low = '', share = '', high = ''] =
    /clamp\((\d+)px,\s*([\d.]+)vw,\s*(\d+)px\)/.exec(token(/rootFontSize = '([^']+)'/)) ?? [];
  return Math.min(Math.max((width * Number(share)) / 100, Number(low)), Number(high));
}

describe('What a hand can hit while arranging', () => {
  it.each([
    { width: 390, least: 44 },
    { width: 1440, least: 44 },
    { width: 2560, least: 64 },
  ])('gives every control at least $least pixels at $width wide', ({ width, least }) => {
    const scale = rootAt(width) / 16;
    expect(hitPx * scale).toBeGreaterThanOrEqual(least);
    // Drawn smaller than it hits.
    expect(drawnPx * scale).toBeLessThan(hitPx * scale);
  });

  it.each(['IconButton', 'ArrangeControls', 'ArrangePill'].map((name, at) => ({ name, at })))(
    "sizes what $name draws by the theme's hit, not a number of its own",
    ({ at }) => {
      expect(sheets[at]).toContain('var(--wall-float-hit)');
    },
  );

  it('spaces neighbors so their hit areas meet and never overlap', () => {
    // The theme gives the gap (--wall-float-apart); the tile's controls use it.
    expect(sheets[1]).toContain('--apart: var(--wall-float-apart)');
  });
});

// A window the board is fitted to, unless a test says otherwise.
const fitted = (isFitted: boolean) => {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: isFitted && query === FIT_QUERY,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  );
};

describe('New row', () => {
  // What the board saved last, as each tile's id and whether it begins a row.
  let saved: { id: string; isRowStart?: boolean }[] = [];
  beforeEach(() => {
    saved = [];
    fitted(true);
    let kept = board({ key: 'test', canArrange: true });
    stubApi({
      'GET /boards/{key}': () => kept,
      'PUT /boards/{key}': ({ body }) => {
        saved = body.items.map(({ id, isRowStart }) => ({ id, ...(isRowStart && { isRowStart }) }));
        kept = { ...kept, ...body, isArranged: true };
        return kept;
      },
    });
  });

  it.each([
    { presses: 1, isRowStart: true },
    { presses: 2, isRowStart: false },
  ])('pressed $presses times, saves isRowStart $isRowStart', async ({ presses, isRowStart }) => {
    await arrange();
    await userEvent.click(press('Rex'));
    const toggle = within(screen.getByRole('toolbar', { name: 'Arranging' })).getByRole('button', {
      name: 'New row',
    });
    for (let time = 0; time < presses; time++) await userEvent.click(toggle);
    expect(toggle).toHaveAttribute('aria-pressed', String(isRowStart));
    await waitFor(() => {
      expect(saved.find((each) => each.id === 'rex')).toEqual({
        id: 'rex',
        ...(isRowStart && { isRowStart }),
      });
    });
  });

  it.each([
    { where: 'on the first tile', tile: 'Clock', isFitted: true },
    { where: 'on a board in one column', tile: 'Rex', isFitted: false },
  ])('is not offered $where', async ({ tile, isFitted }) => {
    fitted(isFitted);
    await arrange();
    await userEvent.click(press(tile));
    expect(screen.queryByRole('button', { name: 'New row' })).toBeNull();
  });

  it('travels with its tile when the tile moves', async () => {
    await arrange();
    await userEvent.click(press('Rex'));
    await userEvent.click(screen.getByRole('button', { name: 'New row' }));
    press('Rex').focus();
    await userEvent.keyboard('{ArrowRight}');
    await waitFor(() => {
      expect(saved).toEqual([{ id: 'test.clock' }, { id: 'tom' }, { id: 'rex', isRowStart: true }]);
    });
  });
});
