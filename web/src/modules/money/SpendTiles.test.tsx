import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitLayout as layout } from '@/test/fitLayout';
import { moneyBudget } from '@/test/wireFixtures';
import { stubResizeObservers } from '@/test/resizeObservers';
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
    const observers = stubResizeObservers();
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
      observers.sized((target) => target === tile);
    });
    expect(await screen.findByText('+2 more')).toBeInTheDocument();
  });
});

// The narrow tile is the last seven days; early in the month only the days of
// the month are drawn, each with its own level.
describe('the narrow spending squares', () => {
  it.each([
    {
      day: 3,
      want: [
        ['1', '2'],
        ['2', '0'],
        ['3', '4'],
      ],
    },
    {
      day: 9,
      want: [
        ['3', '4'],
        ['4', '0'],
        ['5', '0'],
        ['6', '0'],
        ['7', '0'],
        ['8', '0'],
        ['9', '0'],
      ],
    },
  ])('shade the right dates on day $day', async ({ day, want }) => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ day }) });
    renderUi(<SpendCalendarTile settings={undefined} size="1x1" />, { route: '/money' });
    const week = await screen.findByRole('img', { name: 'Spending each day this week' });
    const drawn = [...(week.children as HTMLCollectionOf<HTMLElement>)]
      .filter((cell) => 'day' in cell.dataset)
      .map((cell) => [cell.dataset['day'], cell.dataset['level']]);
    expect(drawn).toEqual(want);
  });
});
