import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { mealsModule } from './module';

function Board() {
  return (
    <BoardPage
      board="week"
      title="Week"
      defaults={[{ id: 'meals.week', widget: 'meals.week', size: '1x2' }]}
    />
  );
}

const host = defineModule({
  id: 'week',
  name: 'Week',
  routes: [{ path: '/week', Component: Board }],
});

// The clock is a little after noon in the household's zone (Chicago).
const days = [
  {
    name: 'a Monday',
    at: '2026-12-14T19:00:00Z',
    rows: [
      ['Tonight', 'Chicken fajitas'],
      ['Tue, Dec 15', 'Crock pot pulled pork'],
      ['Wed, Dec 16', 'Pasta bake'],
      ['Thu, Dec 17', 'Leftovers'],
      ['Fri, Dec 18', 'Pizza and a movie'],
      ['Sat, Dec 19', 'Burgers with friends'],
      ['Sun, Dec 20', 'Not planned'],
    ],
  },
  {
    name: 'a Saturday, running into next week',
    at: '2026-12-19T19:00:00Z',
    rows: [
      ['Tonight', 'Burgers with friends'],
      ['Sun, Dec 20', 'Not planned'],
      ['Mon, Dec 21', 'Chicken fajitas'],
      ['Tue, Dec 22', 'Crock pot pulled pork'],
      ['Wed, Dec 23', 'Pasta bake'],
      ['Thu, Dec 24', 'Leftovers'],
      ['Fri, Dec 25', 'Pizza and a movie'],
    ],
  },
];

async function openWeek(at: string) {
  renderModule(host, {
    at: '/week',
    beside: [mealsModule],
    api: { 'GET /session': () => session({ serverTime: at }) },
  });
  await userEvent.click(
    await screen.findByRole('button', { name: 'Open Dinners this week full screen' }),
  );
  return screen.findByRole('dialog', { name: /Dinners this week/ });
}

describe('Dinners this week', () => {
  it.each(days)(
    '$name: seven days from tonight, tonight first, in a sheet',
    async ({ at, rows }) => {
      const sheet = await openWeek(at);
      const drawn = within(sheet)
        .getAllByText(/^(Tonight|\w{3}, \w{3} \d+)$/)
        .map((day) => [day.textContent, day.nextElementSibling?.textContent]);
      expect(drawn).toEqual(rows);
    },
  );

  it('opens a dinner from the sheet as Dinner tonight does, and a day with none is not a button', async () => {
    const sheet = await openWeek('2026-12-14T19:00:00Z');
    expect(within(sheet).queryByRole('button', { name: /Plan/ })).not.toBeInTheDocument();
    expect(within(sheet).getByText('Not planned').closest('button')).toBeNull();
    await userEvent.click(within(sheet).getByRole('button', { name: 'Open Pasta bake' }));
    expect(await screen.findByRole('heading', { name: 'Pasta bake' })).toBeVisible();
  });

  it('lists tonight first on the tile, and leaves the page where it is', async () => {
    renderModule(host, {
      at: '/week',
      beside: [mealsModule],
      api: { 'GET /session': () => session({ serverTime: '2026-12-16T19:00:00Z' }) },
    });
    expect(await screen.findByText('Tonight')).toBeVisible();
    expect(screen.queryByText('Mon')).not.toBeInTheDocument();
    await userEvent.click(
      screen.getByRole('button', { name: 'Open Dinners this week full screen' }),
    );
    expect(await screen.findByRole('dialog', { name: /Dinners this week/ })).toBeVisible();
    expect(
      screen.queryByText('No page of this module is at this address.'),
    ).not.toBeInTheDocument();
  });
});
