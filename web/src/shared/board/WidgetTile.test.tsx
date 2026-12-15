import { Button, Text } from '@mantine/core';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { resetBoards, useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget } from './widget';
import type { Placement, SettingsProperties } from './widget';
import { useTestDinner } from './useTestDinner';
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

describe('WidgetTile with a query', () => {
  it('says it is loading, then why it failed, and tries again when asked', async () => {
    let isOpen = false;
    stubApi({
      'GET /api/v1/dinner': () =>
        isOpen
          ? json({ dishes: ['Fajitas', 'rice'] })
          : json({ title: 'Bad Gateway', detail: 'The kitchen is closed.' }, 502),
    });
    renderUi(<DinnerTile />);
    expect(screen.getByText('Loading')).toBeVisible();
    expect(await screen.findByRole('alert')).toHaveTextContent('The kitchen is closed.');

    isOpen = true;
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Fajitas and rice')).toBeVisible();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('says so when there is nothing to show', async () => {
    stubApi({ 'GET /api/v1/dinner': () => json({ dishes: [] }) });
    renderUi(<DinnerTile />);
    expect(await screen.findByText('No dinner planned')).toBeVisible();
  });
});

describe('WidgetTile actions', () => {
  const wall = { authenticated: true, kind: 'device', canAdmin: false };
  const people = {
    people: [{ id: 1, name: 'Colton', color: '#9ec9ff', role: 'parent', hasPin: true }],
  };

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
      'GET /api/v1/session': () => json(wall),
      'GET /api/v1/people': () => json(people),
      'POST /api/v1/session/pin': () =>
        json({ ...wall, kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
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
    await userEvent.click(await gate.findByRole('button', { name: /Colton/ }));
    for (const digit of '1234') {
      await userEvent.click(gate.getByRole('button', { name: digit }));
    }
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
  beforeEach(() => {
    resetBoards();
  });

  it('offers them while arranging, and the board keeps them with the tile', async () => {
    let saved: unknown;
    vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) => {
      const url = input instanceof Request ? input.url : input.toString();
      if (!url.includes('/boards/shelves')) return Promise.reject(new Error('no server'));
      if (init?.method !== 'PUT') {
        return Promise.resolve(json({ key: 'shelves', isArranged: false, items: [] }));
      }
      saved = JSON.parse(typeof init.body === 'string' ? init.body : '{}');
      return Promise.resolve(json({ key: 'shelves', isArranged: true, ...(saved as object) }));
    });
    renderUi(<ShelfBoard />);
    expect(screen.getByText('1 rows of films')).toBeVisible();
    // Not offered until a parent is arranging.
    expect(screen.queryByRole('button', { name: 'Settings for Shelf' })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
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
