import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import type { BoardItem } from '@/lib/wire';
import { Button, Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { board, moduleSettings, session } from '@/test/wireFixtures';
import { useHeldQuery } from '@/test/useHeldQuery';
import { useTestDinner } from '@/test/useTestDinner';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget } from './widget';
import type { Placement, SettingsProperties } from './widget';
import { WidgetTile } from './WidgetTile';
import type { TileAction } from './WidgetTile';

function DinnerTile() {
  const query = useTestDinner();
  return (
    <WidgetTile
      label="Dinner"
      query={query}
      isEmpty={(dinner) => dinner.dishes.length === 0}
      emptyTitle="No dinner planned"
    >
      {(dinner) => <Text>{dinner.dishes.join(' and ')}</Text>}
    </WidgetTile>
  );
}

// Past the eight seconds after which a waiting tile says it is taking long.
const LONG_WAIT_MS = 9000;

function HeldTile({ isHeld }: { isHeld: boolean }) {
  const query = useHeldQuery(isHeld);
  return (
    <WidgetTile label="Held" query={query}>
      {(dinner) => <Text>{dinner.dishes.join(' and ')}</Text>}
    </WidgetTile>
  );
}

describe('a waiting WidgetTile after a long wait', () => {
  it.each([
    { name: 'a read being fetched', isHeld: false, hasTryAgain: true },
    { name: 'a read held back (disabled)', isHeld: true, hasTryAgain: false },
  ])('offers Try again only for $name', async ({ isHeld, hasTryAgain }) => {
    vi.useFakeTimers();
    try {
      stubApi({});
      renderUi(<HeldTile isHeld={isHeld} />);
      await act(async () => {
        await vi.advanceTimersByTimeAsync(LONG_WAIT_MS);
      });
      expect(screen.getByText('Still loading')).toBeVisible();
      expect(screen.queryByRole('button', { name: 'Try again' }) !== null).toBe(hasTryAgain);
    } finally {
      vi.useRealTimers();
    }
  });
});

describe('WidgetTile with a query', () => {
  it('says it is loading, then why it failed, and tries again when asked', async () => {
    let isOpen = false;
    stubApi({
      'GET /modules/{id}/settings': () =>
        isOpen
          ? moduleSettings({ settings: { dishes: ['Fajitas', 'rice'] } })
          : refuse(500, 'The kitchen is closed.'),
    });
    renderUi(<DinnerTile />);
    expect(screen.getByText('Loading')).toBeVisible();
    expect(await screen.findByRole('alert')).toHaveTextContent('The kitchen is closed.');

    isOpen = true;
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Fajitas and rice')).toBeVisible();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it.each([
    { name: 'nothing to show yet waits quietly', hasShown: false },
    { name: 'what it showed stays', hasShown: true },
  ])('when the server cannot be reached, $name', async ({ hasShown }) => {
    let isUp = hasShown;
    stubApi({
      'GET /modules/{id}/settings': () =>
        isUp
          ? moduleSettings({ settings: { dishes: ['Fajitas', 'rice'] } })
          : refuse(503, 'Service unavailable'),
    });
    const { client } = renderUi(<DinnerTile />);
    if (hasShown) {
      expect(await screen.findByText('Fajitas and rice')).toBeVisible();
      isUp = false;
      await act(() => client.refetchQueries());
    }
    await waitFor(() => {
      expect(client.getQueryCache().getAll()[0]?.state.status).toBe('error');
    });
    expect(screen.queryByText('Fajitas and rice') !== null).toBe(hasShown);
    expect(screen.queryByText('Loading') !== null).toBe(!hasShown);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('says so when there is nothing to show', async () => {
    stubApi({ 'GET /modules/{id}/settings': () => moduleSettings({ settings: { dishes: [] } }) });
    renderUi(<DinnerTile />);
    expect(await screen.findByText('No dinner planned')).toBeVisible();
  });
});

function MoneyTile({ isLive = false }: { isLive?: boolean }) {
  const query = useTestDinner();
  return (
    <WidgetTile
      label="Budget"
      query={query}
      {...(isLive
        ? {}
        : {
            notConnected: {
              title: 'Budget is not connected',
              detail: 'A parent can connect it.',
            },
          })}
    >
      {(dinner) => <Text>{dinner.dishes.join(' and ')}</Text>}
    </WidgetTile>
  );
}

describe('WidgetTile not connected', () => {
  it('draws the not-connected notice, not an error or an empty list, and goes live without it', async () => {
    stubApi({
      'GET /modules/{id}/settings': () => moduleSettings({ settings: { dishes: ['Fajitas'] } }),
    });
    const view = renderUi(<MoneyTile />);
    expect(screen.getByRole('status')).toHaveTextContent('Budget is not connected');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.queryByText('Nothing here yet')).not.toBeInTheDocument();
    view.unmount();

    renderUi(<MoneyTile isLive />);
    expect(await screen.findByText('Fajitas')).toBeVisible();
    expect(screen.queryByText('Budget is not connected')).not.toBeInTheDocument();
  });
});

describe('WidgetTile refused reads', () => {
  const wall = session({ kind: 'device', canAdmin: false });

  it('says "Not shown here" on a 403 and hints at nothing', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: false, role: 'kid' }),
      'GET /modules/{id}/settings': () => refuse(403, 'Budget Secret is for parents.'),
    });
    renderUi(<DinnerTile />);
    expect(await screen.findByText('Not shown here')).toBeVisible();
    expect(screen.queryByText(/Secret/)).not.toBeInTheDocument();
    expect(screen.queryByText('This did not load')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('says "Locked" on a 423 with no way to unlock where nobody can be asked', async () => {
    stubApi({
      'GET /modules/{id}/settings': () => refuse(423, 'locked'),
    });
    renderUi(<DinnerTile />);
    expect(await screen.findByText('Locked')).toBeVisible();
    expect(screen.queryByText('This did not load')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Unlock' })).not.toBeInTheDocument();
  });

  it('offers a kid on the wall the same state, with a PIN for a parent', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: false, role: 'kid' }),
      'GET /modules/{id}/settings': () => refuse(423, 'locked'),
    });
    renderUi(<DinnerTile />);
    expect(await screen.findByText('Locked')).toBeVisible();
    expect(await screen.findByRole('button', { name: 'Unlock' })).toBeVisible();
  });

  it('lets a parent unlock a locked wall and then reads again', async () => {
    let isOpen = false;
    stubApi({
      'GET /session': () => wall,
      'POST /session/pin': () => {
        isOpen = true;
        return { ...wall, kind: 'pin', canAdmin: true, personId: 1, role: 'parent' };
      },
      'GET /modules/{id}/settings': () =>
        isOpen ? moduleSettings({ settings: { dishes: ['Soup'] } }) : refuse(423, 'locked'),
    });
    renderUi(<DinnerTile />);
    await userEvent.click(await screen.findByRole('button', { name: 'Unlock' }));
    const gate = within(await screen.findByRole('dialog'));
    for (const digit of '1234') {
      await userEvent.click(gate.getByRole('button', { name: digit }));
    }
    await userEvent.click(gate.getByRole('button', { name: 'OK' }));
    expect(await screen.findByText('Soup')).toBeVisible();
  });

  it('as a parent, a 403 is still just not shown', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true, role: 'parent' }),
      'GET /modules/{id}/settings': () => refuse(403, 'no'),
    });
    renderUi(<DinnerTile />);
    expect(await screen.findByText('Not shown here')).toBeVisible();
  });
});

describe('WidgetTile actions', () => {
  const wall = session({ kind: 'device', canAdmin: false });

  it('draws one or two as buttons and more as a menu', async () => {
    const ran: string[] = [];
    const action = (label: string): TileAction => ({
      label,
      onRun: () => {
        ran.push(label);
      },
    });
    const view = renderUi(
      <WidgetTile label="Films" actions={[action('Ask'), action('Search')]}>
        <Text>Shelf</Text>
      </WidgetTile>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Search' }));
    expect(ran).toEqual(['Search']);
    view.unmount();

    renderUi(
      <WidgetTile label="Films" actions={[action('Ask'), action('Search'), action('Clear')]}>
        <Text>Shelf</Text>
      </WidgetTile>,
    );
    expect(screen.queryByRole('button', { name: 'Clear' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'More for Films' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Clear' }));
    expect(ran).toEqual(['Search', 'Clear']);
  });

  it('asks for a parent PIN on the wall before one that is for parents', async () => {
    const onRun = vi.fn();
    stubApi({
      'GET /session': () => wall,
      'POST /session/pin': () => ({
        ...wall,
        kind: 'pin',
        canAdmin: true,
        personId: 1,
        role: 'parent',
      }),
    });
    renderUi(
      <WidgetTile label="Rewards" actions={[{ label: 'Give a star', onRun, isForParents: true }]}>
        <Text>Stars</Text>
      </WidgetTile>,
    );
    // Wait until the screen knows it is a wall.
    await waitFor(async () => {
      await userEvent.click(screen.getByRole('button', { name: 'Give a star' }));
      expect(screen.getByRole('dialog')).toBeVisible();
    });
    expect(onRun).not.toHaveBeenCalled();
    const gate = within(screen.getByRole('dialog'));
    for (const digit of '1234') {
      await userEvent.click(gate.getByRole('button', { name: digit }));
    }
    await userEvent.click(gate.getByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(onRun).toHaveBeenCalledOnce();
    });
  });

  it('runs at once where there is no wall to unlock', async () => {
    const onRun = vi.fn();
    renderUi(
      <WidgetTile label="Rewards" actions={[{ label: 'Give a star', onRun, isForParents: true }]}>
        <Text>Stars</Text>
      </WidgetTile>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Give a star' }));
    expect(onRun).toHaveBeenCalledOnce();
  });
});

interface Shelf {
  rows: number;
}

function ShelfSettings({ settings, onChange }: SettingsProperties<Shelf>) {
  return (
    <Button
      onClick={() => {
        onChange({ rows: settings.rows + 1 });
      }}
    >
      {`One more row than ${String(settings.rows)}`}
    </Button>
  );
}

const shelf = defineWidget({
  id: 'sample.shelf',
  name: 'A shelf',
  sizes: ['2x1'],
  parse: (raw): Shelf => {
    const rows = typeof raw === 'object' && raw !== null && 'rows' in raw ? raw.rows : undefined;
    return { rows: typeof rows === 'number' ? rows : 1 };
  },
  Settings: ShelfSettings,
  Component: ({ settings }) => (
    <WidgetTile label="Shelf">
      <Text>{`${String(settings.rows)} rows of films`}</Text>
    </WidgetTile>
  ),
});

const sample = defineModule({ id: 'sample', name: 'Sample', widgets: [shelf] });
const defaults: readonly Placement[] = [
  { id: 'sample.shelf', widget: 'sample.shelf', size: '2x1' },
];

function ShelfBoard() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('shelves', { defaults });
  return (
    <RegistryProvider modules={[sample]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

describe('a widget with settings of its own', () => {
  it('offers them while arranging, and the board keeps them with the tile', async () => {
    let saved: { items: BoardItem[] } | undefined;
    stubApi({
      'GET /boards/{key}': () =>
        saved
          ? { ...board({ key: 'shelves', isArranged: true, canArrange: true }), ...saved }
          : board({ key: 'shelves', canArrange: true }),
      'PUT /boards/{key}': ({ body }) => {
        saved = body;
        return { ...board({ key: 'shelves', isArranged: true, canArrange: true }), ...body };
      },
    });
    renderUi(<ShelfBoard />);
    expect(await screen.findByText('1 rows of films')).toBeVisible();
    // Not offered until a parent is arranging.
    expect(screen.queryByRole('button', { name: 'Settings for Shelf' })).not.toBeInTheDocument();

    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Shelf' }));
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Shelf' }));
    await userEvent.click(await screen.findByRole('button', { name: 'One more row than 1' }));

    expect(await screen.findByText('2 rows of films')).toBeVisible();
    await waitFor(() => {
      expect(saved).toEqual({
        items: [{ id: 'sample.shelf', widget: 'sample.shelf', size: '2x1', settings: { rows: 2 } }],
      });
    });
  });
});

describe('a family tile is filled unless its widget asks to be light', () => {
  it.each([
    { name: 'says nothing', props: {}, variant: 'accent', hasDot: false },
    { name: 'asks to be light', props: { isLight: true }, variant: undefined, hasDot: true },
    {
      name: 'asks to be light and leads',
      props: { isLight: true, emphasis: 'lead' as const },
      variant: 'contrast',
      hasDot: false,
    },
  ])('a family tile that $name', ({ props, variant, hasDot }) => {
    renderUi(
      <WidgetTile label="Family tile" owner="family" {...props}>
        <Text>Inside</Text>
      </WidgetTile>,
    );
    const variants = ['accent', 'contrast'].filter(
      (each) => document.querySelector(`[data-variant="${CSS.escape(each)}"]`) !== null,
    );
    expect(variants).toEqual(variant === undefined ? [] : [variant]);
    const heading = screen.getByRole('heading', { name: 'Family tile' });
    expect(heading.dataset['dot'] !== undefined).toBe(hasDot);
  });
});
