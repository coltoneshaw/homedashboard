import { readFileSync } from 'node:fs';
import path from 'node:path';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { moduleList } from '@/test/wireFixtures';
import { modules } from '@/app/modules';
import { everyday, ThemedMantine, TileFrameContext } from '@/shared/ds';
import type { TileFrame } from '@/shared/ds';
import { RegistryProvider } from '@/shared/board';
import type { Module } from '@/shared/board';

/*
The checkable parts of docs/tile-checklist.md, run on every widget every
module declares. A new tile is picked up by being listed in its module; it
does not add itself here and cannot opt out. What needs eyes (design,
wall and phone screenshots) is Keith's and stays in the PR.

The owner's four standing widget rules (22 December), as far as a machine can
check them: rule 2 (bar, track and segment at most 6 px, today mark at most 12
px) and rule 4 (no default size above half the wall) are here; rule 1's
overflow at 390 px is in web/e2e/phoneFit.spec.ts, because jsdom cannot
measure. Rule 3 and the type sizes in rule 1 are human checks.
*/

/**
The wall a board starts on is 6 across and 3 down (18 cells); half of it is 9.
*/
/**
The owner's limits, in px (22 December). The tokens that hold them are checked against these
in shared/ds/progress/Bars.test.ts.
*/
const barMaxPx = 6;
const todayMarkMaxPx = 12;

const wallCells = 6 * 3;
const halfWall = wallCells / 2;

/**
Widgets whose default size is above half the wall today. Each has a task with
Pamela to bring it down; remove the line when that lands. The check is not
weakened for them: a widget not listed here fails.
*/
const largeDefaultSizeTasks: Record<string, string> = {};

/**
Tiles that fetch and have no Preview yet, each in a module another owner is
building. Each needs its owner to add a Preview; remove the line when it
lands. The check is not weakened for them: a tile not listed here fails.
*/
const fetchWithoutPreviewTasks = new Set<string>(['today.leave', 'today.plan', 'goals.money']);

/**
Tiles that draw no Tile of their own until their answer is in (or when it is empty, refused or
locked), so the board has no pick to draw on them yet. Each is a gap in the board, not in the
tile: Board should draw the pick over a tile whatever it holds. Remove an id when that lands;
an id here that is now pickable fails, so the list only shrinks.
*/
const notPickableWhile: Record<'waiting' | 'empty' | 'down' | 'locked', ReadonlySet<string>> = {
  waiting: new Set([
    'chores.grabs',
    'chores.person',
    'chores.race',
    'chores.week',
    'goals.about',
    'goals.goal',
    'goals.history',
    'goals.mine',
    'goals.pace',
    'goals.people',
    'goals.record',
    'goals.steps',
    'me.day',
    'me.next',
    'me.person',
    'me.todos',
    'meals.groceries',
    'meals.stock',
    'meals.tonight',
    'meals.week',
  ]),
  empty: new Set([
    'goals.about',
    'goals.goal',
    'goals.history',
    'goals.kept',
    'goals.mine',
    'goals.pace',
    'goals.people',
    'goals.record',
    'goals.steps',
    'me.day',
    'me.next',
    'me.person',
    'me.todos',
  ]),
  down: new Set([
    'chores.grabs',
    'chores.person',
    'chores.race',
    'chores.week',
    'goals.about',
    'goals.goal',
    'goals.history',
    'goals.mine',
    'goals.pace',
    'goals.people',
    'goals.record',
    'goals.steps',
    'me.day',
    'me.next',
    'me.person',
    'me.todos',
    'meals.groceries',
    'meals.stock',
    'meals.tonight',
    'meals.week',
  ]),
  locked: new Set([
    'chores.grabs',
    'chores.person',
    'chores.race',
    'chores.week',
    'goals.about',
    'goals.goal',
    'goals.history',
    'goals.mine',
    'goals.pace',
    'goals.people',
    'goals.record',
    'goals.steps',
    'me.day',
    'me.next',
    'me.person',
    'me.todos',
    'meals.groceries',
    'meals.stock',
    'meals.tonight',
    'meals.week',
  ]),
};

function cells(size: string) {
  const [across = 0, down = 0] = size.split('x').map(Number);
  return across * down;
}

/**
The height a stylesheet gives a selector, in px. Only the tokens a bar may use are
known; anything else fails, so a new height has to be added here on purpose.
*/
const knownPx: Record<string, number> = {
  'var(--wall-bar-max)': barMaxPx,
  'var(--wall-bar-sm)': 4,
  'var(--wall-today-max)': todayMarkMaxPx,
  'var(--mantine-spacing-xs)': 4,
};

/**
Segments set their height through `--segments-height`; every value it is given must be a known cap.
*/
function segmentHeights(css: string) {
  return Array.from(
    css.matchAll(/--segments-height:\s*([^;]+);/g),
    (m) => knownPx[m[1]?.trim() ?? ''],
  );
}

function read(file: string) {
  return readFileSync(path.resolve(import.meta.dirname, '..', file), 'utf8');
}

function heightOf(css: string, selector: string) {
  const block = new RegExp(String.raw`\.${selector}\s*\{([^}]*)\}`).exec(css)?.[1] ?? '';
  const declaration = /(?<![-\w])height:\s*([^;]+);/.exec(block)?.[1]?.trim();
  if (declaration === undefined) return undefined;
  const raw = /^(\d+)px$/.exec(declaration);
  return raw ? Number(raw[1]) : knownPx[declaration];
}

describe('progress weight (rule 2)', () => {
  it('Segments are never given a height above the cap', () => {
    const css = read('shared/ds/progress/Segments.module.css');
    expect(css).toMatch(/\.cell\s*\{[^}]*height:\s*var\(--segments-height\)/);
    const heights = segmentHeights(css);
    expect(heights.length).toBeGreaterThan(0);
    for (const height of heights) {
      expect(height, 'a height the check does not know').toBeDefined();
      expect(height).toBeLessThanOrEqual(barMaxPx);
    }
  });

  it.each([
    ['CategoryBars track', read('shared/ds/lists/CategoryBars.module.css'), 'track', barMaxPx],
    ['ClockTile track', read('modules/basics/ClockTile.module.css'), 'track', barMaxPx],
    ['PaceBar today mark', read('shared/ds/progress/PaceBar.module.css'), 'pace', todayMarkMaxPx],
  ])('%s is no taller than its cap', (_name, css, selector, cap) => {
    const height = heightOf(css, selector);
    expect(height, 'a height the check does not know').toBeDefined();
    expect(height).toBeLessThanOrEqual(cap);
  });
});

type Widget = NonNullable<Module['widgets']>[number];

const tiles = modules.flatMap((module) =>
  (module.widgets ?? []).map((widget) => ({ moduleId: module.id, widget })),
);

/**
What the shell around every tile asks for, whoever the tile is: who is at the
screen, which modules are on, who is in the family. Not the tile's own data,
so a tile need not declare it.
*/
const shell: Record<string, () => unknown> = {
  'GET /session': () => ({
    authenticated: false,
    kind: 'none',
    isLocked: false,
    canAdmin: false,
    serverTime: '2026-12-14T10:05:00Z',
    clockFrozen: true,
    timezone: 'America/New_York',
    layoutMode: 'auto',
    colorScheme: 'auto',
    publicUrl: '',
  }),
  'GET /modules': () => moduleList(),
  'GET /people': () => ({ people: [] }),
  // Which connections are on: the board hides tiles whose connection is off.
  'GET /integrations/states': () => ({ states: [] }),
  // Nothing saved: the module's own parser gives its defaults.
  'GET /modules/{id}/settings': () => ({ settings: null }),
};

/**
Whether a requested route (`GET /modules/calendar/settings`) is the one a key
names (`GET /modules/{id}/settings`).
*/
function isRouteFor(key: string, route: string) {
  const pattern = key.replaceAll(/[.*+?^$()|[\]\\]/g, '\\$&').replaceAll(/\{[^}]+\}/g, '[^/]+');
  return new RegExp(`^${pattern}$`).test(route);
}

type Server = 'down' | 'locked';

/**
Stands in for a server that answers every request the same way.
*/
function serve(mode: Server) {
  vi.stubGlobal(
    'fetch',
    vi.fn(() => {
      switch (mode) {
        case 'down': {
          return Promise.resolve(
            Response.json({ title: 'Down', status: 500, detail: 'Broke' }, { status: 500 }),
          );
        }
        case 'locked': {
          return Promise.resolve(
            Response.json({ title: 'Locked', status: 423, detail: 'Locked' }, { status: 423 }),
          );
        }
      }
    }),
  );
}

/**
Answers as the server does when there is nothing, from what the widget declares
(`emptyState`) and the shell; returns the routes asked.
*/
function serveEmpty(widget: Widget) {
  const asked: string[] = [];
  const answers = Object.entries({ ...shell, ...widget.emptyState });
  vi.stubGlobal(
    'fetch',
    vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
      const url = new URL(input instanceof Request ? input.url : String(input), 'http://localhost');
      const route = `${init?.method ?? 'GET'} ${url.pathname.replace('/api/v1', '')}`;
      asked.push(route);
      const found = answers.find(([key]) => isRouteFor(key, route));
      return Promise.resolve(
        found
          ? Response.json(found[1]())
          : Response.json({ title: 'Unexpected', status: 500, detail: route }, { status: 500 }),
      );
    }),
  );
  return asked;
}

function draw(
  widget: Widget,
  size: Widget['sizes'][number],
  { settings, frame }: { settings?: unknown; frame?: TileFrame } = {},
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={everyday}>
        <RegistryProvider modules={modules}>
          <MemoryRouter>
            <TileFrameContext value={frame}>
              {widget.render({
                id: widget.id,
                widget: widget.id,
                size,
                settings,
              })}
            </TileFrameContext>
          </MemoryRouter>
        </RegistryProvider>
      </ThemedMantine>
    </QueryClientProvider>,
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('tile checklist', () => {
  it('finds tiles to check', () => {
    expect(tiles.length).toBeGreaterThan(0);
  });

  describe.each(tiles)('$widget.id', ({ moduleId, widget }) => {
    it('1. is declared once, under its module, with a name', () => {
      expect(widget.id.startsWith(`${moduleId}.`)).toBe(true);
      expect(widget.name.trim()).not.toBe('');
      expect(tiles.filter((tile) => tile.widget.id === widget.id)).toHaveLength(1);
    });

    it('2. its default size is no more than half the wall (rule 4)', () => {
      const first = widget.sizes[0];
      if (Object.hasOwn(largeDefaultSizeTasks, widget.id)) {
        expect(cells(first), `${widget.id} is listed but is no longer large`).toBeGreaterThan(
          halfWall,
        );
        return;
      }
      expect(cells(first), `${widget.id} starts at ${first}`).toBeLessThanOrEqual(halfWall);
    });

    it('2. lists at least one size, each once', () => {
      expect(widget.sizes.length).toBeGreaterThan(0);
      expect(new Set(widget.sizes).size).toBe(widget.sizes.length);
    });

    it('3. settings: every field is named, and a personal tile is not parents-only', () => {
      for (const field of widget.fields) {
        expect(field.key).not.toBe('');
        expect(field.label).not.toBe('');
      }
      expect(widget.isPersonal && widget.isParentsOnly).toBe(false);
    });

    it('3. settings: a stored value that is wrong never throws', () => {
      const wrong = [undefined, 'text', [], { nope: 1, title: 5 }];
      for (const settings of wrong) {
        expect(() => {
          const { unmount } = draw(widget, widget.sizes[0], { settings });
          unmount();
        }).not.toThrow();
      }
    });

    it('6. a tile that fetches has a Preview for the gallery', () => {
      const isFetching = Object.keys(widget.emptyState ?? {}).length > 0;
      if (!isFetching) return;
      if (fetchWithoutPreviewTasks.has(widget.id)) {
        expect(
          widget.renderPreview,
          `${widget.id} has a Preview now: remove it from the list`,
        ).toBe(undefined);
        return;
      }
      expect(
        widget.renderPreview !== undefined || widget.preview !== undefined,
        `${widget.id} fetches and gives no Preview: the gallery would draw the family's own data`,
      ).toBe(true);
    });

    it('6. a gallery tile draws without asking the server, and is not blank', async () => {
      if (!widget.renderPreview) return;
      const fetchSpy = vi.fn(() => {
        throw new Error('the gallery must not fetch');
      });
      vi.stubGlobal('fetch', fetchSpy);
      const { container, unmount } = render(
        <QueryClientProvider client={new QueryClient()}>
          <ThemedMantine surface={everyday}>
            <MemoryRouter>{widget.renderPreview()}</MemoryRouter>
          </ThemedMantine>
        </QueryClientProvider>,
      );
      // Give a query the chance to start before checking.
      await new Promise((resolve) => setTimeout(resolve, 0));
      expect(fetchSpy).not.toHaveBeenCalled();
      expect(container.textContent.length).toBeGreaterThan(0);
      expect(container.textContent).not.toMatch(/\[object|undefined|TypeError/);
      unmount();
    });

    it('5. a locked screen shows no raw server error and does not crash', async () => {
      serve('locked');
      const { container } = draw(widget, widget.sizes[0]);
      await waitFor(() => {
        expect(screen.queryAllByText('Loading')).toHaveLength(0);
      });
      expect(container.textContent).not.toMatch(/\[object|undefined|TypeError/);
    });

    it('4. empty: draws what the server sends when there is nothing, never blank', async () => {
      const asked = serveEmpty(widget);
      const { container } = draw(widget, widget.sizes[0]);
      await waitFor(() => {
        expect(screen.queryAllByText('Loading')).toHaveLength(0);
      });
      // A tile that fetches must declare `emptyState`; it may ask only for what it declares.
      const declared = Object.keys(widget.emptyState ?? {});
      const own = asked.filter((route) =>
        Object.keys(shell).every((key) => !isRouteFor(key, route)),
      );
      expect(own.filter((route) => declared.every((key) => !isRouteFor(key, route)))).toEqual([]);
      expect(screen.queryAllByText('This did not load')).toHaveLength(0);
      expect(container.textContent.length).toBeGreaterThan(0);
      expect(container.textContent).not.toMatch(/\[object|undefined|TypeError/);
    });

    it.each(['waiting', 'empty', 'down', 'locked'] as const)(
      '6. can be picked while arranging when it is %s',
      async (state) => {
        // What Board gives a tile it arranges: a pick press named for the tile.
        const arranged: TileFrame = {
          size: widget.sizes[0],
          arranging: {
            drag: {
              'data-placement': 'tile',
              'data-arranging': true,
              onPointerDown: () => undefined,
              onPointerMove: () => undefined,
              onPointerUp: () => undefined,
              onPointerCancel: () => undefined,
            },
            controls: (name) => <button type="button" data-pick aria-label={name} />,
          },
        };
        if (state === 'empty') serveEmpty(widget);
        else if (state === 'waiting')
          vi.stubGlobal(
            'fetch',
            vi.fn(() => new Promise(() => undefined)),
          );
        else serve(state);
        const { container } = draw(widget, widget.sizes[0], { frame: arranged });
        if (state !== 'waiting') {
          await waitFor(() => {
            expect(screen.queryAllByText('Loading')).toHaveLength(0);
          });
        }
        // The tile draws the pick over itself, and nothing in it presses the tile or
        // lifts a button above the pick (the press rules are off while arranging).
        const isPickable = container.querySelectorAll('[data-pick]').length > 0;
        expect(
          isPickable,
          `${widget.id} while ${state}: ${isPickable ? 'is pickable: take it off the list' : 'has no pick'}`,
        ).toBe(!notPickableWhile[state].has(widget.id));
        expect(container.querySelector('[class*="pressable"], [class*="press_"]')).toBeNull();
      },
    );

    describe.each(widget.sizes)('size %s', (size) => {
      it('4. draws something when the server is down, and never goes blank', async () => {
        serve('down');
        const { container } = draw(widget, size);
        await waitFor(() => {
          expect(screen.queryAllByText('Loading')).toHaveLength(0);
        });
        expect(container.textContent.length).toBeGreaterThan(0);
      });
    });
  });
});
