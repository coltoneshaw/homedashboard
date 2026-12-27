import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitLayout as layout } from '@/test/fitLayout';
import { moneyBudget, moneyDay, outputFact } from '@/test/wireFixtures';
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
    stubApi({
      'GET /money/budget': () =>
        moneyBudget({
          day: 20,
          gone: 65,
          spendingFacts: [
            outputFact({ label: 'weekday', words: 'Sundays cost the most' }),
            outputFact({ label: 'week', words: 'Quieter than last week' }),
            outputFact({ label: 'biggest', words: 'Biggest: Sun 6' }),
          ],
        }),
    });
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

// The narrow tile is this week, Monday to Sunday; days of the month before are
// not drawn, each day so far has its own level and days to come have none.
describe('the narrow spending squares', () => {
  it.each([
    {
      day: 3,
      want: [
        ['1', '2'],
        ['2', '0'],
        ['3', '4'],
        ['4', undefined],
        ['5', undefined],
        ['6', undefined],
      ],
    },
    {
      day: 9,
      want: [
        ['7', '0'],
        ['8', '0'],
        ['9', '0'],
        ['10', undefined],
        ['11', undefined],
        ['12', undefined],
        ['13', undefined],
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

// The narrow tile is this week, Monday to Sunday, so the letters over the
// squares and the dates under them agree. December 2026 starts on a Tuesday:
// the Monday before it is drawn as nothing, days after today as thin marks.
describe('the narrow spending tile', () => {
  it.each([
    ['a Wednesday mid month', 16, ['14', '15', '16', '17', '18', '19', '20'], 0, 4],
    ['the 1st, not a Monday', 1, ['1', '2', '3', '4', '5', '6'], 1, 5],
  ])(
    'on %s draws Monday to Sunday and counts the big days of that week',
    async (_, day, dates, before, later) => {
      layout(400);
      stubApi({
        'GET /money/budget': () =>
          moneyBudget({
            day,
            spending: [
              moneyDay({ day: day - 3, percent: 100, level: 4 }),
              moneyDay({ day, percent: 100, level: 4 }),
            ],
          }),
      });
      renderUi(<SpendCalendarTile settings={undefined} size="1x1" />, { route: '/money' });
      const week = await screen.findByRole('img', { name: 'Spending each day this week' });
      const days = [...week.querySelectorAll<HTMLElement>('[data-day]')].map(
        (each) => each.dataset['day'],
      );
      expect(days).toEqual(dates);
      expect(week.querySelectorAll('[data-after]')).toHaveLength(before);
      expect(week.querySelectorAll('[data-later]')).toHaveLength(later);
      expect(week.querySelector<HTMLElement>('[data-today]')?.dataset['day']).toBe(String(day));
      expect(screen.getByText('big day this week')).toBeInTheDocument();
    },
  );
});
