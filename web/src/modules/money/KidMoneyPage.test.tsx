import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { board, moneyBudget, moneyKid, session } from '@/test/wireFixtures';
import { moneyModule } from './module';

const drawn: { name: string; value: number; color: string }[][] = [];

// jsdom measures every chart as 0 wide and draws nothing, so the slices handed to the donut are what can be seen.
vi.mock('@mantine/charts', async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  DonutChart: ({ data }: { data: (typeof drawn)[number] }) => {
    drawn.push(data);
    return null;
  },
}));

const currency = /[$£€¥₹¢]|\b(?:dollars?|cents?|usd|cad)\b/i;
const AT = '/money';
const asFi = () => session({ kind: 'pin', canAdmin: false, role: 'kid', personId: 3 });

function wordsOnScreen(): string {
  const copy = document.body.cloneNode(true) as HTMLElement;
  for (const style of copy.querySelectorAll('style')) style.remove();
  return copy.textContent;
}

/**
What the server sends a kid with the goal and spending money left out, as it does when a parent gave them none.
*/
function kidWithout(...left: ('goal' | 'spending' | 'family')[]) {
  const kid = moneyKid();
  const { goal, spending, ...rest } = kid;
  return {
    ...rest,
    ...(!left.includes('goal') && { goal }),
    ...(!left.includes('spending') && { spending }),
    family: left.includes('family') ? [] : rest.family,
  };
}

/**
A server that writes down every board and every budget read it is asked for,
so a test can say a kid's page asked for neither the parents' board nor the
family budget. The whole app, with every module's sheet mounted, is
`App.test.tsx`'s.
*/
function watching() {
  const boards: string[] = [];
  const budget = vi.fn(() => moneyBudget());
  return {
    boards,
    budget,
    api: {
      'GET /boards/{key}': ({ path }: { path: Readonly<Record<string, string>> }) => {
        boards.push(path['key'] ?? '');
        return board();
      },
      'GET /money/budget': budget,
      'GET /money/kid': () => moneyKid(),
    },
  } as const;
}

function spendingOfFixture() {
  const spending = moneyKid().spending;
  if (!spending) throw new Error('the fixture has spending money');
  return spending;
}

describe('KidMoneyPage', () => {
  it("draws the goal ring's filled arc dark, not in the kid's own color the tile is already painted with", async () => {
    drawn.length = 0;
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    await screen.findByText('A little behind');
    const done = drawn.at(-1)?.find((slice) => slice.name === 'Done');
    expect(done?.value).toBe(moneyKid().goal?.percent);
    expect(done?.color).toBe('var(--wall-mark, var(--mantine-color-text))');
  });

  it("draws Fi's own goal, spending money and the family's goals as shares and words", async () => {
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    expect(await screen.findByRole('heading', { name: "Fi's money" })).toBeVisible();
    expect(await screen.findByText('A little behind')).toBeVisible();
    expect(screen.getByText('Done around Jul')).toBeVisible();
    expect(screen.getByText('Nearly gone')).toBeVisible();
    expect(screen.getByText('12%')).toBeVisible();
    expect(
      screen.getByLabelText('88 percent of spending money used, 45 percent of the month gone'),
    ).toBeInTheDocument();
    expect(screen.getByText('months in a row')).toBeVisible();
    expect(screen.getByText('17')).toBeVisible();
    expect(screen.getByText('Family trip')).toBeVisible();
    expect(screen.getByText('Getting there')).toBeVisible();
    expect(screen.getByRole('img', { name: 'Days this week with a buy: 3 of 7' })).toBeVisible();
  });

  it('draws the saving streak as plain pills, with no letters and nothing missed', async () => {
    const base = moneyKid().goal;
    if (!base) throw new Error('the fixture has a goal');
    const goal = { ...base, streak: 1, lastSix: [false, false, false, false, false, true] };
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid({ goal }) },
    });
    const row = await screen.findByRole('img', {
      name: 'The last six months, added or not: 1 of 6',
    });
    expect(row.textContent).toBe('');
    expect(row.querySelectorAll('[data-part="letter"]')).toHaveLength(0);
    expect(row.querySelectorAll('[data-state="missed"]')).toHaveLength(0);
    const pills = [...row.querySelectorAll('[data-part="pill"]')];
    expect(pills).toHaveLength(6);
    expect(pills.map((pill) => (pill as HTMLElement).dataset['state'])).toEqual([
      'open',
      'open',
      'open',
      'open',
      'open',
      'done',
    ]);
    expect(screen.getByText('Added this month')).toBeVisible();
  });

  it('says how many months the streak covers when there are several', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    expect(await screen.findByText('Added each of the last 3 months')).toBeVisible();
  });

  it.each([
    { left: 17, big: '17', small: 'days left', row: '17 days left this month: 17 of 17' },
    { left: 1, big: '1', small: 'day left', row: '1 day left this month: 1 of 1' },
  ])(
    'says $left left on the Days left tile, one filled cell a day',
    async ({ left, big, small, row }) => {
      const kid = { ...moneyKid(), daysLeft: left };
      renderModule(moneyModule, {
        at: AT,
        api: { 'GET /session': asFi, 'GET /money/kid': () => kid },
      });
      const cells = await screen.findByRole('img', { name: row });
      expect(cells.children).toHaveLength(left);
      for (const cell of cells.children) expect(cell).toHaveAttribute('data-state', 'done');
      expect(screen.getByText(big)).toBeVisible();
      expect(screen.getByText(small)).toBeVisible();
    },
  );

  it('says Last day on the last day, with no row of days', async () => {
    const kid = { ...moneyKid(), daysLeft: 0 };
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => kid },
    });
    expect(await screen.findByText('Last')).toBeVisible();
    expect(screen.getByText('day')).toBeVisible();
    expect(screen.queryByText(/days? left/)).not.toBeInTheDocument();
    expect(screen.queryByRole('img', { name: /left this month/ })).not.toBeInTheDocument();
  });

  it('draws the buys-this-week days as seven pills with the letters beneath', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    const strip = await screen.findByRole('img', { name: 'Days this week with a buy: 3 of 7' });
    const pills = [...strip.querySelectorAll('[data-part="pill"]')];
    expect(pills).toHaveLength(7);
    expect(pills.filter((pill) => (pill as HTMLElement).dataset['state'] === 'done')).toHaveLength(
      3,
    );
    const letters = [...strip.querySelectorAll('[data-part="letter"]')];
    expect(letters.map((letter) => letter.textContent).join('')).toBe('MTWTFSS');
    expect(pills.every((pill) => pill.textContent === '')).toBe(true);
  });

  it('leads back to everyone on Today, as the picture says', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    const back = await screen.findByRole('link', { name: 'Today' });
    expect(back).toHaveAttribute('href', '/today');
    expect(screen.queryByText('Back to Today')).not.toBeInTheDocument();
  });

  it('scales the left-over bars to the highest month', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    const nov = await screen.findByRole('img', { name: 'Nov: 8 percent kept' });
    const oct = screen.getByRole('img', { name: 'Oct: 15 percent kept' });
    // The highest month is the tallest it gets; the other is in proportion.
    expect(oct.style.height).toBe('70%');
    expect(Number(nov.style.height.replace('%', ''))).toBeCloseTo((8 / 15) * 70, 1);
  });

  it('never shows an amount, a "Show the numbers" button or a sibling or budget', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    await screen.findByText('A little behind');
    expect(wordsOnScreen()).not.toMatch(currency);
    expect(screen.queryByRole('button', { name: /show the numbers/i })).toBeNull();
    expect(screen.queryByText(/budget/i)).toBeNull();
  });

  it('says so, with words, for a kid with no goal and no spending money', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: {
        'GET /session': asFi,
        'GET /money/kid': () => kidWithout('goal', 'spending', 'family'),
      },
    });
    const found = await screen.findAllByText('No saving goal yet');
    expect(found.length).toBeGreaterThan(0);
    expect(screen.getAllByText('No spending money yet').length).toBeGreaterThan(0);
    expect(screen.getByText('No family goals yet')).toBeVisible();
    expect(screen.getAllByText('A parent can give you a goal in Admin.').length).toBeGreaterThan(0);
  });

  it('says less than 1% a day when the share left is under 1% a day', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: { 'GET /session': asFi, 'GET /money/kid': () => moneyKid() },
    });
    const words = await screen.findByText('Less than 1%');
    expect(words).toBeVisible();
    expect(words.closest('[data-layout]')).toHaveAttribute('data-layout', 'stacked');
    expect(screen.queryByText(/Use about/)).toBeNull();
    expect(
      screen.getByText(
        'Use less than 1% of your spending money each day and it lasts to the end of the month',
      ),
    ).toBeVisible();
  });

  it('shows the server words and no daily share when nothing is left', async () => {
    const base = spendingOfFixture();
    renderModule(moneyModule, {
      at: AT,
      api: {
        'GET /session': asFi,
        'GET /money/kid': () => moneyKid({ spending: { ...base, left: 0, words: 'All used up' } }),
      },
    });
    const used = await screen.findAllByText('All used up');
    expect(used.length).toBeGreaterThan(0);
    expect(
      used.some(
        (node) => node.closest<HTMLElement>('[data-layout]')?.dataset['layout'] === 'stacked',
      ),
    ).toBe(true);
    expect(screen.queryByText(/each day and it lasts/)).toBeNull();
    expect(screen.queryByText('Less than 1%')).toBeNull();
  });

  it('shows a whole share a day when at least 1% a day is left', async () => {
    const base = spendingOfFixture();
    renderModule(moneyModule, {
      at: AT,
      api: {
        'GET /session': asFi,
        'GET /money/kid': () => moneyKid({ spending: { ...base, left: 51 } }),
      },
    });
    const line = await screen.findByText(
      'Use about 3% of your spending money each day and it lasts to the end of the month',
    );
    expect(line).toBeVisible();
    const share = screen.getByText('3%');
    expect(share.closest('[data-layout]')).toHaveAttribute('data-layout', 'inline');
  });

  it('draws what the server sent when the kid has only a goal', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: {
        'GET /session': asFi,
        'GET /money/kid': () => kidWithout('spending'),
      },
    });
    expect(await screen.findByText('A little behind')).toBeVisible();
    expect(screen.getAllByText('No spending money yet').length).toBeGreaterThan(0);
  });

  it('says the tiles did not load when the server fails, without a raw error', async () => {
    renderModule(moneyModule, {
      at: AT,
      api: {
        'GET /session': asFi,
        'GET /money/kid': () => refuse(500, 'The disk is on fire'),
      },
    });
    const found = await screen.findAllByText('This did not load');
    expect(found.length).toBeGreaterThan(0);
    expect(screen.queryByText('A little behind')).toBeNull();
  });

  it('draws nothing of Fi when the server refuses the read', async () => {
    renderModule(moneyModule, {
      who: 'wall',
      at: AT,
      api: {
        'GET /session': asFi,
        'GET /money/kid': () => refuse(403, 'Fi only'),
      },
    });
    // One line for the page, never the server's own words.
    expect(await screen.findByText("Fi's money is not shown here.")).toBeVisible();
    expect(screen.queryByText('Not shown here')).toBeNull();
    expect(screen.queryByText('A little behind')).toBeNull();
    expect(wordsOnScreen()).not.toContain('Fi only');
  });

  it("asks only for Fi's own read and board on her phone, also while the session loads", async () => {
    const server = watching();
    renderModule(moneyModule, {
      at: AT,
      api: { ...server.api, 'GET /session': asFi },
    });
    expect(await screen.findByText('A little behind')).toBeVisible();
    // The session is still on its way at the first draw: the parents' board
    // must not be drawn, and so asked for, before the kid's page takes over.
    expect(server.boards).toEqual(['money.kid.3']);
    expect(server.budget).not.toHaveBeenCalled();
  });

  it("asks only for Fi's own read and board at the wall, before and after her PIN", async () => {
    const server = watching();
    let here = session({ kind: 'device', canAdmin: false });
    renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        ...server.api,
        'GET /session': () => here,
        'DELETE /session/pin': () => {
          here = session({ kind: 'device', canAdmin: false });
        },
        'POST /session/pin': () => {
          here = asFi();
          return here;
        },
      },
    });
    await screen.findByText(/Tap your PIN to open your money/);
    for (const digit of '1234') await userEvent.click(screen.getByRole('button', { name: digit }));
    await userEvent.click(screen.getByRole('button', { name: 'OK' }));
    expect(await screen.findByText('A little behind')).toBeVisible();
    expect(server.boards).toEqual(['money.kid.3']);
    expect(server.budget).not.toHaveBeenCalled();
  });

  it("keeps the parents' Money page for a parent and never asks for a kid's read", async () => {
    const asked: string[] = [];
    renderModule(moneyModule, {
      at: AT,
      api: {
        'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
        'GET /money/kid': () => {
          asked.push('kid');
          return moneyKid();
        },
        'GET /money/budget': () => moneyBudget(),
      },
    });
    expect(await screen.findByRole('list', { name: 'Budget by category' })).toBeVisible();
    expect(asked).toEqual([]);
    expect(screen.queryByText('A little behind')).toBeNull();
  });
});
