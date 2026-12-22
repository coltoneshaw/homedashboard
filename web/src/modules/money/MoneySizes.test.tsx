import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { MoneyBudget } from '@/lib/wire';
import { stubApi, renderUi } from '@/test/renderUi';
import { moneyBudget, moneyGroup } from '@/test/wireFixtures';
import {
  budgetUsedWidget,
  budgetWidget,
  daysLeftWidget,
  savingsWidget,
  spendCalendarWidget,
  wentWidget,
} from './widgets';

/**
The Money size sheet (COL-227): what each widget offers, and that each size is drawn.
*/
const SHEET = [
  [budgetUsedWidget, ['1x1', '2x1', '2x2']],
  [daysLeftWidget, ['1x1']],
  [wentWidget, ['1x1', '2x1', '2x2']],
  [budgetWidget, ['1x1', '2x1', '2x2']],
  [savingsWidget, ['1x1', '2x1']],
  [spendCalendarWidget, ['1x1', '2x1', '2x2']],
] as const;

/**
A month 20 days in, so there is a week of spending and a month to compare.
*/
function parentBudget(): MoneyBudget {
  const plain = moneyBudget({ day: 20, gone: 65 });
  return {
    ...plain,
    total: moneyGroup({
      id: 'money.budget',
      name: 'The whole budget',
      percent: 71,
      amounts: { spentCents: 124_600, limitCents: 160_000 },
    }),
    categories: plain.categories.map((category) => ({
      ...category,
      amounts: { spentCents: 30_000, limitCents: 25_000 },
    })),
    spending: Array.from({ length: 20 }, (_, index) => ({
      day: index + 1,
      percent: (index % 5) * 25,
      level: index % 5,
      spentCents: 1000,
    })),
    savings: [
      {
        month: '2026-11-01',
        ofHighest: 90,
        ofTarget: 38,
        savedCents: 300_000,
        targetCents: 800_000,
      },
      {
        month: '2026-12-01',
        ofHighest: 100,
        ofTarget: 42,
        savedCents: 360_000,
        targetCents: 800_000,
      },
    ],
  };
}

function draw(widget: (typeof SHEET)[number][0], size: (typeof SHEET)[number][1][number]) {
  return renderUi(<>{widget.render({ id: widget.id, widget: widget.id, size })}</>, {
    route: '/money',
  });
}

describe('the Money tiles at each size on the size sheet', () => {
  it.each(SHEET.map(([widget, sizes]) => [widget.name, widget, sizes] as const))(
    'offers %s exactly the sizes on the sheet',
    (_name, widget, sizes) => {
      expect(new Set(widget.sizes)).toEqual(new Set(sizes));
    },
  );

  it.each(
    SHEET.flatMap(([widget, sizes]) => sizes.map((size) => [widget.name, size, widget] as const)),
  )('draws %s at %s, with shares and with amounts', async (_name, size, widget) => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ day: 20, gone: 65 }) });
    const plain = draw(widget, size);
    expect(await screen.findByText(widget.name)).toBeVisible();
    expect(screen.queryByText('This did not load')).toBeNull();
    plain.unmount();
    stubApi({ 'GET /money/budget': parentBudget });
    draw(widget, size);
    expect(await screen.findByText(widget.name)).toBeVisible();
    expect(screen.queryByText('This did not load')).toBeNull();
  });

  it('adds what is left and a day to the budget used at 2x1, and where it ends at 2x2', async () => {
    stubApi({ 'GET /money/budget': parentBudget });
    const wide = draw(budgetUsedWidget, '2x1');
    expect(await screen.findByText('$354')).toBeVisible();
    expect(screen.getByText('left for 11 days')).toBeVisible();
    expect(screen.getByText('$32')).toBeVisible();
    expect(screen.queryByText(/At this rate/)).toBeNull();
    wide.unmount();
    draw(budgetUsedWidget, '2x2');
    expect(await screen.findByText(/At this rate the month ends at/)).toBeVisible();
    expect(screen.getByText('$1,744')).toBeVisible();
  });

  it('is one number at 1x1 for the budget used, with no amount of left', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ day: 20, gone: 65 }) });
    draw(budgetUsedWidget, '1x1');
    expect(await screen.findByText('Behind the month')).toBeVisible();
    expect(screen.queryByText(/left for/)).toBeNull();
  });

  it('names the worst limit at 1x1, three bars at 2x1 and every limit with words at 2x2', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ day: 20, gone: 65 }) });
    const small = draw(budgetWidget, '1x1');
    expect(await screen.findByText('Eating out')).toBeVisible();
    expect(screen.getByText('1 over · 0 close')).toBeVisible();
    expect(screen.queryByRole('list', { name: 'Budget by category' })).toBeNull();
    small.unmount();
    const wide = draw(budgetWidget, '2x1');
    expect(await screen.findByRole('list', { name: 'Budget by category' })).toBeVisible();
    expect(screen.queryByText('Over the limit')).toBeNull();
    wide.unmount();
    draw(budgetWidget, '2x2');
    expect(await screen.findByText('1 over · 0 close · 2 on track')).toBeVisible();
    expect(screen.getByText('Over the limit')).toBeVisible();
  });

  it('puts what the marks mean behind the tile info button, not on the tile', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    draw(spendCalendarWidget, '2x2');
    expect(await screen.findByRole('button', { name: /What the marks on .* mean/ })).toBeVisible();
    expect(screen.queryByText(/A darker square is a bigger day/)).toBeNull();
  });

  it('names the biggest share at 1x1, four at 2x1 and every share at 2x2', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    const small = draw(wentWidget, '1x1');
    expect(await screen.findByText('Groceries 70%')).toBeVisible();
    small.unmount();
    const wide = draw(wentWidget, '2x1');
    expect(await screen.findByText('Eating out')).toBeVisible();
    wide.unmount();
    draw(wentWidget, '2x2');
    expect(await screen.findByText('Biggest share')).toBeVisible();
    expect(screen.getByRole('list', { name: 'Where the money went' })).toBeVisible();
  });

  it('draws this week at 1x1 and the whole month with facts from 2x1', async () => {
    stubApi({ 'GET /money/budget': parentBudget });
    const small = draw(spendCalendarWidget, '1x1');
    expect(await screen.findByRole('img', { name: 'Spending each day this week' })).toBeVisible();
    small.unmount();
    draw(spendCalendarWidget, '2x1');
    expect(await screen.findByText(/cost the most/)).toBeVisible();
    expect(screen.getByText(/^Biggest: /)).toBeVisible();
    expect(screen.getByText(/(Quieter|Busier) than last week/)).toBeVisible();
  });

  it('shows how far the savings are at 1x1, as a step in points or dollars', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    const small = draw(savingsWidget, '1x1');
    expect(await screen.findByText('Up 4 points this month')).toBeVisible();
    small.unmount();
    stubApi({ 'GET /money/budget': parentBudget });
    draw(savingsWidget, '1x1');
    expect(await screen.findByText('$600')).toBeVisible();
    expect(screen.getByText(/this month/)).toHaveTextContent('$600 this month');
    expect(screen.getByText('$3,600 of $8,000')).toBeVisible();
  });
});
