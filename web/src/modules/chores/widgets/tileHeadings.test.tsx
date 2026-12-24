import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { BoardPage, defineModule } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderUi';
import { choresModule } from '../module';

// A page title is the page's h1 and a tile's label its h2. A big number, a star or a
// word drawn at a heading's size is a span: a reader jumps between headings, not figures.
function show(placement: Placement) {
  function Harness() {
    return <BoardPage board="tilehost" title="Host" defaults={[placement]} />;
  }
  const host = defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [{ path: '/host', Component: Harness }],
  });
  return renderModule(host, {
    at: '/host',
    beside: [choresModule],
    api: choresStubs(),
    who: 'kid',
    personId: 3,
  });
}

describe('the Chores tiles and their headings', () => {
  it.each([
    { widget: 'chores.mine', size: '1x1' as const, said: [/left this week/] },
    { widget: 'chores.mine', size: '2x2' as const, said: [/left this week/] },
    { widget: 'chores.stars', size: '1x1' as const, said: [/★/] },
    { widget: 'chores.stars', size: '2x2' as const, said: [/★/] },
    { widget: 'chores.race', size: '1x1' as const, said: [/leads|tie|No stars yet/] },
    { widget: 'chores.race', size: '2x2' as const, said: [/leads|tie|No stars yet/] },
    { widget: 'chores.rewards', size: '1x1' as const, said: [/you can get now/] },
    { widget: 'chores.rewards', size: '2x2' as const, said: [/to spend/] },
    { widget: 'chores.bank', size: '1x1' as const, said: [/in the bank/] },
    { widget: 'chores.bank', size: '2x1' as const, said: [/in the bank/] },
    { widget: 'chores.week', size: '1x1' as const, said: [/of/] },
    { widget: 'chores.week', size: '2x2' as const, said: [/of/] },
  ])(
    '$widget at $size has the page h1 and its own label h2, and says its number with its words',
    async ({ widget, size, said }) => {
      show({ id: widget, widget, size });
      await screen.findByRole('heading', { level: 2 });
      expect(screen.getAllByRole('heading').map((one) => one.tagName)).toEqual(['H1', 'H2']);
      for (const words of said) expect(screen.getAllByText(words).length).toBeGreaterThan(0);
    },
  );

  it("a person's tile has the name as its one heading, an h2", async () => {
    show({
      id: 'chores.person:4',
      widget: 'chores.person',
      size: '2x1',
      settings: { personId: 4 },
    });
    expect(await screen.findByRole('heading', { name: 'Wren', level: 2 })).toBeVisible();
    expect(screen.getAllByRole('heading').map((one) => one.tagName)).toEqual(['H1', 'H2']);
  });
});
