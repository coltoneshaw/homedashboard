import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import type { MoneyBudget } from '@/lib/wire';
import { resetBoards } from '@/shared/board';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { moneyBudget, moneyCategory, moneyGroup, session } from '@/test/wireFixtures';
import { MoneyPage } from './MoneyPage';
import { moneyDefaults as defaults } from './moneyDefaults';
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

describe('MoneyPage', () => {
  it('starts with all ten tiles at their declared sizes', () => {
    expect(defaults.map((d) => `${d.widget}:${d.size}`)).toEqual([
      'money.used:1x1',
      'money.days:1x1',
      'goals.goal:1x1',
      'goals.goal:1x1',
      'goals.goal:1x1',
      'money.went:2x1',
      'money.budget:2x2',
      'money.savings:2x1',
      'money.spending:2x2',
    ]);
  });

  beforeEach(() => {
    resetBoards();
  });

  it('lists the limits the server sends, the ones reached first, as percentages', async () => {
    open();
    // The first draw of the file waits for who is here, then the board: slow on a busy machine.
    const rows = within(
      await screen.findByRole('list', { name: 'Budget by category' }, { timeout: 5000 }),
    ).getAllByRole('listitem');
    // The first line counts them; the pot is not a limit, so it is not a bar here.
    expect(rows).toHaveLength(4);
    expect(rows[0]).toHaveTextContent('1 over · 0 close · 2 on track');
    expect(rows[1]).toHaveTextContent('Eating out');
    expect(rows[1]).toHaveTextContent('132%');
    expect(rows[1]).toHaveTextContent('Over the limit');
    expect(rows[2]).toHaveTextContent('Kids activities');
    expect(rows[2]).toHaveTextContent('72%');
    expect(rows[3]).toHaveTextContent('Groceries');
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
    expect(rows).toHaveLength(2);
    expect(rows[0]).toHaveTextContent('0 over · 0 close · 1 on track');
    expect(rows[1]).toHaveTextContent("Fi's pocket money");
    expect(rows[1]).toHaveTextContent('25%');
    expect(
      within(screen.getByRole('list', { name: 'Budget by category' })).queryByText('Groceries'),
    ).toBeNull();
  });

  it('says there is no budget to show a reader the server sends none of it', async () => {
    open(moneyBudget({ categories: [] }));
    expect(await screen.findByText('No budget to show')).toBeVisible();
    expect(screen.queryByRole('list', { name: 'Budget by category' })).toBeNull();
  });

  it('shows the year of the limit its tile follows, a mark a month', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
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
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: '' }} />, { route: '/money' });
    expect(await screen.findByText('No category picked')).toBeVisible();
  });

  it('says it is loading while the year of its limit is on the way', () => {
    stubApi({ 'GET /money/budget': () => new Promise<never>(() => undefined) as never });
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: 'money.category.c-eating' }} />, {
      route: '/money',
    });
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('says why the year did not load and offers another try', async () => {
    stubApi({ 'GET /money/budget': () => refuse(500, 'The budget would not answer') });
    renderUi(<YearSoFarTile size="2x1" settings={{ follow: 'money.category.c-eating' }} />, {
      route: '/money',
    });
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('says its category has gone, and how to pick another', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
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
        amounts: { spentCents: 124_600, limitCents: 160_000 },
      }),
      categories: plain.categories.map((category, index) =>
        index === 0
          ? { ...category, amounts: { spentCents: 30_000, limitCents: 25_000 } }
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
    expect(screen.getByText('$300 of $250')).toBeVisible();
  });

  it('hides every amount a parent is sent when the numbers are hidden', async () => {
    const plain = moneyBudget();
    open({
      ...plain,
      total: moneyGroup({
        id: 'money.budget',
        name: 'The whole budget',
        percent: 61,
        amounts: { spentCents: 124_600, limitCents: 160_000 },
      }),
      categories: plain.categories.map((category, index) =>
        index === 0
          ? { ...category, amounts: { spentCents: 30_000, limitCents: 25_000 } }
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
    expect(screen.queryByText('$300 of $250')).toBeNull();
    expect(wordsOnScreen()).not.toMatch(currency);
    expect(screen.getAllByRole('img', { name: 'Hidden' }).length).toBeGreaterThan(0);
  });

  it('never shows an amount of money when none is sent', async () => {
    open();
    await screen.findByRole('list', { name: 'Budget by category' });
    expect(wordsOnScreen()).not.toMatch(currency);
    for (const labelled of document.body.querySelectorAll('[aria-label]')) {
      expect(labelled.getAttribute('aria-label')).not.toMatch(currency);
    }
    // Every number on the screen is a percentage, a count or a day: none has a decimal point or a thousands comma.
    expect(wordsOnScreen()).not.toMatch(/\d[.,]\d/);
  });
});
