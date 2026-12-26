import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitLayout as layout } from '@/test/fitLayout';
import { moneyBudget } from '@/test/wireFixtures';
import { renderUi, stubApi } from '@/test/renderUi';
import { SpendCalendarTile } from './SpendTiles';

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

// The alert band can arrive after the page has measured: the cell then gets
// shorter without a new draw, and the facts under the number must refit.
describe('the facts of the spending calendar when the cell changes after the first draw', () => {
  it('fold into the more line when the cell gets shorter', async () => {
    const watched: { target: Element; fire: () => void }[] = [];
    vi.stubGlobal(
      'ResizeObserver',
      class {
        unobserve = vi.fn();
        disconnect = vi.fn();
        constructor(private readonly callback: () => void) {}
        observe(target: Element) {
          watched.push({ target, fire: this.callback });
        }
      },
    );
    layout(400);
    stubApi({ 'GET /money/budget': () => moneyBudget({ day: 20, gone: 65 }) });
    renderUi(<SpendCalendarTile settings={undefined} size="2x1" />, {
      route: '/money',
    });
    const facts = await screen.findByRole('list', { name: 'About the month' });
    expect(facts.querySelectorAll('[role="listitem"]').length).toBeGreaterThan(1);
    expect(screen.queryByText(/\+\d+ more/)).toBeNull();
    vi.restoreAllMocks();
    layout(110);
    const tile = facts.closest('[data-tile]');
    act(() => {
      for (const { target, fire } of watched) if (target === tile) fire();
    });
    expect(await screen.findByText('+2 more')).toBeInTheDocument();
  });
});
