import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { MoneyBudget } from '@/lib/wire';
import { stubApi, renderUi } from '@/test/renderUi';
import { sentence } from '@/test/sentence';
import { moneyBudget, moneyGroup, moneySavings, moneySpend, outputFact } from '@/test/wireFixtures';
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
      amounts: moneySpend({ spentCents: 124_600, limitCents: 160_000 }),
    }),
    categories: plain.categories.map((category) => ({
      ...category,
      amounts: moneySpend({ spentCents: 30_000, limitCents: 25_000 }),
    })),
    spending: Array.from({ length: 20 }, (_, index) => ({
      day: index + 1,
      percent: (index % 5) * 25,
      level: index % 5,
      spentCents: 1000,
    })),
    savings: [
      moneySavings({
        month: '2026-11-01',
        ofHighest: 90,
        ofTarget: 38,
        savedCents: 300_000,
        targetCents: 800_000,
      }),
      moneySavings({ ofTarget: 42, savedCents: 360_000, targetCents: 800_000 }),
    ],
  };
}

/**
Six shares of the month's spending, with a limit and what was spent for each when the reader is a parent.
*/
function sixShares(isParent: boolean): MoneyBudget {
  const plain = moneyBudget({ day: 20, gone: 65 });
  const rows = [
    { percent: 40, spentCents: 50_000 },
    { percent: 25, spentCents: 20_000 },
    { percent: 15, spentCents: 12_000 },
    { percent: 10, spentCents: 9000 },
    { percent: 6, spentCents: 6000 },
    { percent: 4, spentCents: 3000 },
  ];
  const categories = plain.categories.slice(0, 1).flatMap((template) =>
    rows.map((row, index) => ({
      ...template,
      id: `money.category.c${index + 1}`,
      name: `Cat ${index + 1}`,
      ...(isParent && { amounts: { spentCents: row.spentCents, limitCents: 100_000 } }),
    })),
  );
  return {
    ...plain,
    categories,
    went: rows.map((row, index) => ({
      id: `money.category.c${index + 1}`,
      name: `Cat ${index + 1}`,
      percent: row.percent,
      lastMonthPercent: 10,
    })),
  };
}

function isAfter(first: Node, second: Node): boolean {
  return Boolean(first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING);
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
    expect(screen.getByText(sentence('left for 11 days'))).toBeVisible();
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
    expect(await screen.findByText('Spending slowly')).toBeVisible();
    expect(screen.queryByText(/left for/)).toBeNull();
  });

  it('names the worst limit at 1x1, three bars at 2x1 and every limit with words at 2x2', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ day: 20, gone: 65 }) });
    const small = draw(budgetWidget, '1x1');
    expect(await screen.findByText('Eating out')).toBeVisible();
    expect(screen.getByText(sentence('1 over · 0 close'))).toBeVisible();
    expect(screen.queryByRole('list', { name: 'Budget by category' })).toBeNull();
    small.unmount();
    const wide = draw(budgetWidget, '2x1');
    expect(await screen.findByRole('list', { name: 'Budget by category' })).toBeVisible();
    expect(screen.queryByText('Over the limit')).toBeNull();
    wide.unmount();
    draw(budgetWidget, '2x2');
    expect(
      await screen.findByText('Eating out is over its limit. The other two are on track.'),
    ).toBeVisible();
    expect(screen.getByText('Over the limit')).toBeVisible();
  });

  it('puts what the marks mean behind the tile info button, not on the tile', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    draw(spendCalendarWidget, '2x2');
    expect(await screen.findByRole('button', { name: /What the marks on .* mean/ })).toBeVisible();
    expect(screen.queryByText(/A darker square is a bigger day/)).toBeNull();
  });

  it('names the biggest share at 1x1, ranks the shares at 2x1 and says it in a sentence at 2x2', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    const small = draw(wentWidget, '1x1');
    expect(await screen.findByText('Groceries')).toBeVisible();
    expect(screen.getByText('70%')).toBeVisible();
    small.unmount();
    const wide = draw(wentWidget, '2x1');
    expect(await screen.findByText('Eating out')).toBeVisible();
    wide.unmount();
    draw(wentWidget, '2x2');
    expect(
      await screen.findByText(sentence('Groceries took the most: 70% of what was spent.')),
    ).toBeVisible();
    expect(screen.getByRole('list', { name: 'Where the money went' })).toBeVisible();
  });

  it('draws this week at 1x1 and the whole month with the server facts from 2x1', async () => {
    stubApi({
      'GET /money/budget': () => ({
        ...parentBudget(),
        spendingFacts: [
          outputFact({ label: 'weekday', words: 'Sundays cost the most' }),
          outputFact({ label: 'week', words: 'Quieter than last week' }),
          outputFact({ label: 'biggest', words: 'Biggest: Sun 6' }),
        ],
      }),
    });
    const small = draw(spendCalendarWidget, '1x1');
    expect(await screen.findByRole('img', { name: 'Spending each day this week' })).toBeVisible();
    small.unmount();
    draw(spendCalendarWidget, '2x1');
    expect(await screen.findByText('Sundays cost the most')).toBeVisible();
    expect(screen.getByText('Biggest: Sun 6')).toBeVisible();
    expect(screen.getByText('Quieter than last week')).toBeVisible();
  });

  it('shows how far the savings are at 1x1, as a step in points or dollars', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    const small = draw(savingsWidget, '1x1');
    expect(await screen.findByText(sentence('Up 4 points this month'))).toBeVisible();
    small.unmount();
    stubApi({ 'GET /money/budget': parentBudget });
    draw(savingsWidget, '1x1');
    expect(await screen.findByText('$600')).toBeVisible();
    expect(screen.getByText(/this month/)).toHaveTextContent('$600 this month');
    expect(screen.getByText('$3,600 of $8,000')).toBeVisible();
  });

  it.each([
    ['a parent', parentBudget, 'Spending fast', ['$354', '$32']],
    [
      'a reader sent no amounts',
      () => moneyBudget({ day: 20, gone: 65 }),
      'Spending slowly',
      ['39%', '3.5%'],
    ],
  ] as const)(
    'draws the budget used at 2x1 for %s with the month word and the stats',
    async (_who, budget, month, figures) => {
      stubApi({ 'GET /money/budget': budget });
      draw(budgetUsedWidget, '2x1');
      expect(await screen.findAllByText(month)).toHaveLength(1);
      for (const figure of figures) expect(screen.getByText(figure)).toBeVisible();
      expect(screen.getByText(sentence('left for 11 days'))).toBeVisible();
      expect(screen.getByText('a day keeps to the budget')).toBeVisible();
    },
  );

  it.each([
    ['a parent', true, ['$500', '$200', '$120', '$90', '$60', '$30']],
    ['a reader sent no amounts', false, ['40%', '25%', '15%', '10%', '6%', '4%']],
  ] as const)('lists all six shares at 2x1 for %s', async (_who, isParent, words) => {
    stubApi({ 'GET /money/budget': () => sixShares(isParent) });
    draw(wentWidget, '2x1');
    for (const word of words) expect(await screen.findByText(word)).toBeVisible();
    expect(screen.getByText('Cat 6')).toBeVisible();
  });

  it.each([
    ['1x1', 'Up 4 points this month'],
    ['2x1', 'Up 4 points this month'],
  ] as const)('puts the savings step in the label row at %s', async (size, step) => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    draw(savingsWidget, size);
    const badge = await screen.findByText(sentence(step));
    expect(screen.getAllByText(sentence(step))).toHaveLength(1);
    // In the row of the label, so before the figure that starts the body of the tile.
    expect(isAfter(screen.getByText('All savings'), badge)).toBe(true);
    expect(isAfter(badge, screen.getByText('saved'))).toBe(true);
  });
});
