import { screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import type { MoneyBudget } from '@/lib/wire';
import { resetBoards } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyBudget, moneyCategory } from '@/test/wireFixtures';
import { MoneyPage } from './MoneyPage';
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
The Money page over a server that sends this reader `budget`.
*/
function open(budget: MoneyBudget = moneyBudget()) {
  stubApi({ 'GET /money/budget': () => budget });
  renderUi(<MoneyPage />, { route: '/money' });
}

describe('MoneyPage', () => {
  beforeEach(() => {
    resetBoards();
  });

  it('lists the limits the server sends, the ones reached first, as percentages', async () => {
    open();
    const rows = within(
      await screen.findByRole('list', { name: 'Budget by category' }),
    ).getAllByRole('listitem');
    // The pot is not a limit: it is something to follow, not a bar here.
    expect(rows).toHaveLength(3);
    expect(rows[0]).toHaveTextContent('Eating out');
    expect(rows[0]).toHaveTextContent('Limit reached');
    expect(rows[0]).toHaveTextContent('Nothing left this month');
    expect(rows[1]).toHaveTextContent('Kids activities');
    expect(rows[1]).toHaveTextContent('72% used');
    expect(rows[1]).toHaveTextContent('Going fast');
    expect(rows[2]).toHaveTextContent('Groceries');
    expect(rows[2]).toHaveTextContent('On pace');
    expect(screen.getByText('1 of 3 at their limit')).toBeVisible();
    expect(screen.getByText('Day 14 of 31 · the line is today')).toBeVisible();
  });

  it('shows a reader who was given one category that category and nothing else', async () => {
    open(
      moneyBudget({
        categories: [moneyCategory({ name: "Philip's pocket money", percent: 25, months: [] })],
      }),
    );
    const rows = within(
      await screen.findByRole('list', { name: 'Budget by category' }),
    ).getAllByRole('listitem');
    expect(rows).toHaveLength(1);
    expect(rows[0]).toHaveTextContent("Philip's pocket money");
    expect(rows[0]).toHaveTextContent('Room left');
    expect(screen.getByText('Every category has room left')).toBeVisible();
    expect(screen.queryByText('Groceries')).toBeNull();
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

  it('shows the budget used and the days left from the server', async () => {
    open();
    expect(await screen.findByText('Budget used')).toBeVisible();
    expect(await screen.findByRole('img', { name: '14 of 31 days gone' })).toBeVisible();
    expect(screen.getByText('17')).toBeVisible();
    expect(screen.getByRole('progressbar', { name: /Budget \d+ percent used/ })).toBeVisible();
  });

  it('has no sample tiles left', async () => {
    open();
    await screen.findByRole('list', { name: 'Budget by category' });
    expect(screen.queryByText('Waiting for a yes')).toBeNull();
    expect(screen.queryByText('Monthly check-in')).toBeNull();
  });

  it('never shows an amount of money', async () => {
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
