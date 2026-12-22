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
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={everyday}>
        <RegistryProvider modules={modules}>
          <MemoryRouter>
            {widget.render({ id: widget.id, widget: widget.id, size, settings })}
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
