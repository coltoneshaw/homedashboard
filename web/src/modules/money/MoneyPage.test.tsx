import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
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

async function unlock() {
  for (const digit of ['1', '2', '3', '4']) {
    await userEvent.click(screen.getByRole('button', { name: digit }));
  }
}

describe('MoneyPage', () => {
  it('opens locked, with the PIN pad and nothing about the budget', () => {
    renderUi(<MoneyPage />, { route: '/money' });
    expect(screen.getByRole('heading', { name: 'Money is for parents' })).toBeVisible();
    expect(screen.getByText('Sample screen: any four numbers open it')).toBeVisible();
    expect(screen.queryByText("This month's budget")).toBeNull();
    expect(screen.queryByRole('button', { name: 'Lock' })).toBeNull();
  });

  it('unlocks with four numbers and locks again', async () => {
    renderUi(<MoneyPage />, { route: '/money' });
    await userEvent.click(screen.getByRole('button', { name: '1' }));
    await userEvent.click(screen.getByRole('button', { name: '2' }));
    await userEvent.click(screen.getByRole('button', { name: '3' }));
    expect(screen.queryByText("This month's budget")).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: '4' }));
    expect(screen.getByText("This month's budget")).toBeVisible();
    expect(screen.getByText('Waiting for a yes')).toBeVisible();
    expect(screen.getByRole('status')).toHaveTextContent('Sample content');

    await userEvent.click(screen.getByRole('button', { name: 'Lock' }));
    expect(screen.getByRole('heading', { name: 'Money is for parents' })).toBeVisible();
    expect(screen.queryByText("This month's budget")).toBeNull();
  });

  it('lists categories at their limit first, then the rest as percentages', async () => {
    renderUi(<MoneyPage />, { route: '/money' });
    await unlock();
    const rows = within(screen.getByRole('list', { name: 'Budget by category' })).getAllByRole(
      'listitem',
    );
    expect(rows).toHaveLength(8);
    expect(rows[0]).toHaveTextContent('Eating out');
    expect(rows[0]).toHaveTextContent('Limit reached');
    expect(rows[1]).toHaveTextContent('Limit reached');
    expect(rows[2]).toHaveTextContent('Kids activities');
    expect(rows[2]).toHaveTextContent('72% used');
    expect(rows[2]).toHaveTextContent('Going fast');
    expect(rows[7]).toHaveTextContent('Room left');
    expect(screen.getByText('2 of 8 at their limit')).toBeVisible();
  });

  it('moves an approval to Decided with the answer it got', async () => {
    renderUi(<MoneyPage />, { route: '/money' });
    await unlock();
    const waiting = screen.getByRole('list', { name: 'Waiting for a yes' });
    const decided = screen.getByRole('list', { name: 'Decided' });
    const [cleats = waiting, lego = waiting] = within(waiting).getAllByRole('listitem');
    expect(cleats).toHaveTextContent('New soccer cleats for Philip');

    await userEvent.click(within(cleats).getByRole('button', { name: 'Yes' }));
    await userEvent.click(within(lego).getByRole('button', { name: 'Not now' }));

    expect(within(waiting).getAllByRole('listitem')).toHaveLength(2);
    expect(within(waiting).queryByText('New soccer cleats for Philip')).toBeNull();
    const [latest, earlier] = within(decided).getAllByRole('listitem');
    expect(latest).toHaveTextContent('A Lego set with star money');
    expect(latest).toHaveTextContent('Not now');
    expect(earlier).toHaveTextContent('New soccer cleats for Philip');
    expect(earlier).toHaveTextContent('Yes');
  });

  it('shows the money goals and the year in percentages, counts and words', async () => {
    renderUi(<MoneyPage />, { route: '/money' });
    await unlock();
    expect(screen.getByText('Summer camp fund')).toBeVisible();
    expect(screen.getByText('42% of the way')).toBeVisible();
    expect(screen.getByRole('heading', { name: '8 of 12 months under' })).toBeVisible();
    expect(
      screen.getByRole('img', { name: 'Months under the eating out limit: 8 of 12' }),
    ).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'We did it' }));
    expect(screen.getByRole('heading', { name: 'Done for this month' })).toBeVisible();
  });

  it('never shows an amount of money, locked or unlocked', async () => {
    renderUi(<MoneyPage />, { route: '/money' });
    expect(wordsOnScreen()).not.toMatch(currency);
    await unlock();
    expect(wordsOnScreen()).not.toMatch(currency);
    for (const labelled of document.body.querySelectorAll('[aria-label]')) {
      expect(labelled.getAttribute('aria-label')).not.toMatch(currency);
    }
    // Every number on the screen is a percentage, a count or a day: none has a decimal point or a thousands comma.
    expect(wordsOnScreen()).not.toMatch(/\d[.,]\d/);
  });
});
