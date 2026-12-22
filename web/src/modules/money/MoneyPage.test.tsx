import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import type { MoneyBudget } from '@/lib/wire';
import { resetBoards } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyBudget, moneyCategory, session } from '@/test/wireFixtures';
import { MoneyPage } from './MoneyPage';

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
  beforeEach(() => {
    resetBoards();
  });

  it('lists the limits the server sends, the ones reached first, as percentages', async () => {
    open();
    // The first draw of the file waits for who is here, then the board: slow on a busy machine.
    const rows = within(
      await screen.findByRole('list', { name: 'Budget by category' }, { timeout: 5000 }),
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

  it('labels the money goals as sample content, and the budget not', async () => {
    open();
    const budget = await screen.findByRole('list', { name: 'Budget by category' });
    const goals = screen.getByText('Money goals').closest('[data-testid="sample-tile"]');
    expect(goals).not.toBeNull();
    const note = (goals as HTMLElement).parentElement?.querySelector('[data-testid="sample-note"]');
    expect(note).toHaveTextContent('This is sample content');
    expect(budget.closest('[data-testid="sample-tile"]')).toBeNull();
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
    expect(rows).toHaveLength(1);
    expect(rows[0]).toHaveTextContent("Fi's pocket money");
    expect(rows[0]).toHaveTextContent('Room left');
    expect(screen.getByText('Every category has room left')).toBeVisible();
    expect(screen.queryByText('Groceries')).toBeNull();
  });

  it('says there is no budget to show a reader the server sends none of it', async () => {
    open(moneyBudget({ categories: [] }));
    expect(await screen.findByText('No budget to show')).toBeVisible();
    expect(screen.queryByRole('list', { name: 'Budget by category' })).toBeNull();
  });

  it('shows the year of the limit its tile is set to, a mark a month', async () => {
    open();
    expect(await screen.findByText('No category picked')).toBeVisible();
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(
      screen.getByRole('button', { name: 'Settings for How the year is going' }),
    );
    const panel = await screen.findByRole('dialog');
    // Only the limits are offered: a pot has no month to go over.
    const which = await within(panel).findByRole('combobox', { name: 'Which limit' });
    expect(within(which).queryByRole('option', { name: 'Money: Summer camp' })).toBeNull();
    await userEvent.selectOptions(which, 'Money: Eating out budget');
    await userEvent.click(within(panel).getByRole('button', { name: 'Save' }));
    // October was under, November went over, and December is not finished.
    expect(await screen.findByRole('heading', { name: '1 of 2 months under' })).toBeVisible();
    expect(
      screen.getByRole('img', { name: /Months under the limit, Eating out budget/ }),
    ).toBeVisible();
  });

  it('moves an approval to Decided with the answer it got', async () => {
    open();
    const waiting = await screen.findByRole('list', { name: 'Waiting for a yes' });
    const decided = screen.getByRole('list', { name: 'Decided' });
    const [cleats = waiting, lego = waiting] = within(waiting).getAllByRole('listitem');
    expect(cleats).toHaveTextContent('New soccer cleats for Fi');

    await userEvent.click(within(cleats).getByRole('button', { name: 'Yes' }));
    await userEvent.click(within(lego).getByRole('button', { name: 'Not now' }));

    expect(within(waiting).getAllByRole('listitem')).toHaveLength(2);
    expect(within(waiting).queryByText('New soccer cleats for Fi')).toBeNull();
    const [latest, earlier] = within(decided).getAllByRole('listitem');
    expect(latest).toHaveTextContent('A Lego set with star money');
    expect(latest).toHaveTextContent('Not now');
    expect(earlier).toHaveTextContent('New soccer cleats for Fi');
    expect(earlier).toHaveTextContent('Yes');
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
