import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { MoneyBudget } from '@/lib/wire';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import { refuse, renderModule, renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  moneyBudget,
  moneyCategory,
  moneyGroup,
  moneySpend,
  outputAnswer,
  session,
} from '@/test/wireFixtures';
import { moneyModule } from './module';
import { MoneyPage } from './MoneyPage';
import { moneyDefaults as defaults } from './moneyDefaults';
import { BudgetTile } from './LimitsTile';
import { YearSoFarTile } from './MoneyTiles';

const currency = /[$£€¥₹¢]|\b(?:dollars?|cents?|usd|cad)\b/i;

/**
Every word on the screen, without the theme's style sheets.
*/
function wordsOnScreen(): string {
  const copy = document.body.cloneNode(true) as HTMLElement;
  for (const style of copy.querySelectorAll('style')) style.remove();
  return copy.textContent;
}

/**
The Money page, for a parent at the screen, over a server that sends this reader `budget`.
*/
function open(budget: MoneyBudget = moneyBudget()) {
  stubApi({
    'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
    'GET /money/budget': () => budget,
  });
  renderUi(<MoneyPage />, { route: '/money' });
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('MoneyPage', () => {
  it('starts with all nine tiles at their declared sizes', () => {
    expect(defaults.map((d) => `${d.widget}:${d.size}`)).toEqual([
      'money.used:1x1',
      'money.days:1x1',
      'money.went:2x1',
      'money.budget:2x2',
      'money.spending:2x1',
      'money.savings:2x1',
      'money.flow:2x1',
      'money.coming:2x1',
      'money.accounts:2x1',
    ]);
  });

  it('lists the limits the server sends, the ones reached first, as percentages', async () => {
    open();
    // The first draw of the file waits for who is here, then the board: slow on a busy machine.
    const rows = within(
      await screen.findByRole('list', { name: 'Budget by category' }, { timeout: 5000 }),
    ).getAllByRole('listitem');
    // A sentence over the list says which is over and that the rest are on track; the pot is not a limit, so it is not a bar here.
    expect(
      screen.getByText('Eating out is over its limit. The other two are on track.'),
    ).toBeVisible();
    expect(rows).toHaveLength(3);
    expect(rows[0]).toHaveTextContent('Eating out');
    expect(rows[0]).toHaveTextContent('132%');
    expect(rows[0]).toHaveTextContent('Over the limit');
    expect(rows[1]).toHaveTextContent('Kids activities');
    expect(rows[1]).toHaveTextContent('72%');
    expect(rows[2]).toHaveTextContent('Groceries');
  });

  // On a board that fits its window the tile gets a fixed box: it shows the
  // rows that fit whole, and "+N more" opens every limit.
  it('shows the limits that fit whole and opens the rest from "+N more"', async () => {
    fitLayout(fitRow + fitGap + fitLine);
    renderModule(moneyModule, {
      at: '/money',
      api: {
        'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
        'GET /boards/{key}': () => board(),
        'GET /money/budget': () => moneyBudget(),
      },
    });
    const rows = await screen.findByRole('list', { name: 'Budget by category' });
    expect(within(rows).getAllByRole('listitem')).toHaveLength(1);
    expect(within(rows).getByText('Eating out')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Show all 3 limits' }));
    const sheet = await screen.findByRole('list', { name: 'Every limit' });
    expect(
      within(sheet)
        .getAllByRole('listitem')
        .map(
          (row) => within(row).getByText(/^(Eating out|Kids activities|Groceries)$/).textContent,
        ),
    ).toEqual(['Eating out', 'Kids activities', 'Groceries']);
  });

  it('does not label the budget as sample content', async () => {
    open();
    const budget = await screen.findByRole('list', { name: 'Budget by category' });
    const tile = budget.closest('[data-sized]');
    expect(tile).not.toBeNull();
    expect(within(tile as HTMLElement).queryByText('Sample')).not.toBeInTheDocument();
  });

  it('shows a reader who was given one category that category and nothing else', async () => {
    open(
      moneyBudget({
        categories: [moneyCategory({ name: "Fi's pocket money", percent: 25, months: [] })],
      }),
    );
    const rows = within(
      await screen.findByRole('list', { name: 'Budget by category' }),
    ).getAllByRole('listitem');
    expect(screen.getByText("Fi's pocket money is on track.")).toBeVisible();
    expect(rows).toHaveLength(1);
    expect(rows[0]).toHaveTextContent("Fi's pocket money");
    expect(rows[0]).toHaveTextContent('25%');
    expect(
      within(screen.getByRole('list', { name: 'Budget by category' })).queryByText('Groceries'),
    ).toBeNull();
  });

  it('says there is no budget to show a reader the server sends none of it', async () => {
    open(moneyBudget({ categories: [] }));
    expect(await screen.findByText('No budget to show')).toBeVisible();
    expect(screen.queryByRole('list', { name: 'Budget by category' })).toBeNull();
  });

  it('says only that there is no budget on the smallest size', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ categories: [] }) });
    renderUi(<BudgetTile size="1x1" settings={{}} />, { route: '/money' });
    expect(await screen.findByText('No budget to show')).toBeVisible();
    expect(screen.queryByText(/Visibility/)).toBeNull();
  });

  it('shows the year of the limit its tile follows, a mark a month', async () => {
    stubApi({ 'GET /outputs/read': () => ({ answers: [outputAnswer()] }) });
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: 'money.category.c-eating' }} />, {
      route: '/money',
    });
    // October was under, November went over, and December is not finished.
    expect(await screen.findByRole('heading', { name: '1 of 2 months under' })).toBeVisible();
    expect(
      screen.getByRole('img', { name: /Months under the limit, Eating out budget/ }),
    ).toBeVisible();
  });

  it('asks for a category until its tile follows one', async () => {
    stubApi({});
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: '' }} />, { route: '/money' });
    expect(await screen.findByText('No category picked')).toBeVisible();
  });

  it('says it is loading while the year of its limit is on the way', () => {
    stubApi({ 'GET /outputs/read': () => new Promise<never>(() => undefined) });
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: 'money.category.c-eating' }} />, {
      route: '/money',
    });
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('says why the year did not load and offers another try', async () => {
    stubApi({ 'GET /outputs/read': () => refuse(500, 'The budget would not answer') });
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: 'money.category.c-eating' }} />, {
      route: '/money',
    });
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('tells a parent its category has gone, and how to pick another', async () => {
    stubApi({
      'GET /outputs/read': () => ({
        answers: [
          outputAnswer({
            key: 'money.category.c-removed',
            standing: 'unavailable',
            name: '',
            reason: 'gone',
          }),
        ],
      }),
      'GET /session': () => session({ kind: 'pin', personId: 1, role: 'parent', canAdmin: true }),
    });
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: 'money.category.c-removed' }} />, {
      route: '/money',
    });
    expect(await screen.findByText('That category has gone')).toBeVisible();
    expect(screen.getByText(/pick another of the budget's limits/)).toBeVisible();
    expect(screen.queryByText('No category picked')).toBeNull();
  });

  it('shows the budget used and the days left from the server', async () => {
    open();
    expect(await screen.findByText('Budget used')).toBeVisible();
    expect(await screen.findByRole('img', { name: '14 of 31 days gone' })).toBeVisible();
    expect(screen.getByText('17')).toBeVisible();
    expect(screen.getByRole('img', { name: /Budget \d+ percent used/ })).toBeVisible();
  });

  it('has no sample tiles left', async () => {
    open();
    await screen.findByRole('list', { name: 'Budget by category' });
    expect(screen.queryByText('Waiting for a yes')).toBeNull();
    expect(screen.queryByText('Monthly check-in')).toBeNull();
  });

  it('shows the amounts a parent is sent, and only those', async () => {
    const plain = moneyBudget();
    open({
      ...plain,
      total: moneyGroup({
        id: 'money.budget',
        name: 'The whole budget',
        percent: 61,
        amounts: moneySpend({ spentCents: 124_600, limitCents: 160_000 }),
      }),
      categories: plain.categories.map((category, index) =>
        index === 0
          ? { ...category, amounts: moneySpend({ spentCents: 30_000, limitCents: 25_000 }) }
          : category,
      ),
      spending: plain.spending.map((day) => ({ ...day, spentCents: 1000 })),
      savings: plain.savings.map((month) => ({
        ...month,
        savedCents: 500_000,
        targetCents: 800_000,
      })),
    });
    expect(await screen.findByText('$1,246 of $1,600')).toBeVisible();
    // A limit's amount and its limit are columns of their own.
    expect(screen.getAllByText('$300').length).toBeGreaterThan(0);
    expect(screen.getByText('$250')).toBeVisible();
  });

  it('hides every amount a parent is sent when the numbers are hidden', async () => {
    const plain = moneyBudget();
    open({
      ...plain,
      total: moneyGroup({
        id: 'money.budget',
        name: 'The whole budget',
        percent: 61,
        amounts: moneySpend({ spentCents: 124_600, limitCents: 160_000 }),
      }),
      categories: plain.categories.map((category, index) =>
        index === 0
          ? { ...category, amounts: moneySpend({ spentCents: 30_000, limitCents: 25_000 }) }
          : category,
      ),
      spending: plain.spending.map((day) => ({ ...day, spentCents: 1000 })),
      savings: plain.savings.map((month) => ({
        ...month,
        savedCents: 500_000,
        targetCents: 800_000,
      })),
    });
    expect(await screen.findByText('$1,246 of $1,600')).toBeVisible();
    expect(wordsOnScreen()).toMatch(currency);
    await userEvent.click(screen.getByRole('button', { name: 'Hide the numbers' }));
    expect(screen.queryByText('$1,246 of $1,600')).toBeNull();
    expect(screen.queryByText('$300')).toBeNull();
    expect(screen.queryByText('$250')).toBeNull();
    expect(wordsOnScreen()).not.toMatch(currency);
    expect(screen.getAllByRole('img', { name: 'Hidden' }).length).toBeGreaterThan(0);
  });

  it('never shows an amount of money when none is sent', async () => {
    open();
    await screen.findByRole('list', { name: 'Budget by category' });
    expect(wordsOnScreen()).not.toMatch(currency);
    for (const labeled of document.body.querySelectorAll('[aria-label]')) {
      expect(labeled.getAttribute('aria-label')).not.toMatch(currency);
    }
    // Every number on the screen is a percentage, a count or a day: none has a decimal point or a thousands comma.
    expect(wordsOnScreen()).not.toMatch(/\d[.,]\d/);
  });
});
