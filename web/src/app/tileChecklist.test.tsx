import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { modules } from '@/app/modules';
import { everyday, ThemedMantine } from '@/shared/ds';
import { RegistryProvider } from '@/shared/board';
import type { Module } from '@/shared/board';

/*
The checkable parts of docs/tile-checklist.md, run on every widget every
module declares. A new tile is picked up by being listed in its module; it
does not add itself here and cannot opt out. What needs eyes (design,
wall and phone screenshots) is Keith's and stays in the PR.
*/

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
  'GET /modules': () => ({ modules: [] }),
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

function draw(widget: Widget, size: Widget['sizes'][number], settings?: unknown) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={everyday}>
        <RegistryProvider modules={modules}>
          <MemoryRouter>
            {widget.render({
              id: widget.id,
              widget: widget.id,
              size,
              settings,
            })}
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
          const { unmount } = draw(widget, widget.sizes[0], settings);
          unmount();
        }).not.toThrow();
      }
    });

    it('6. a gallery tile draws without asking the server', async () => {
      if (!widget.renderPreview) return;
      const fetchSpy = vi.fn(() => {
        throw new Error('the gallery must not fetch');
      });
      vi.stubGlobal('fetch', fetchSpy);
      const { unmount } = render(
        <QueryClientProvider client={new QueryClient()}>
          <ThemedMantine surface={everyday}>
            <MemoryRouter>{widget.renderPreview()}</MemoryRouter>
          </ThemedMantine>
        </QueryClientProvider>,
      );
      // Give a query the chance to start before checking.
      await new Promise((resolve) => setTimeout(resolve, 0));
      expect(fetchSpy).not.toHaveBeenCalled();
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
      const asked: string[] = [];
      const answers = Object.entries({ ...shell, ...widget.emptyState });
      vi.stubGlobal(
        'fetch',
        vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
          const url = new URL(
            input instanceof Request ? input.url : String(input),
            'http://localhost',
          );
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
