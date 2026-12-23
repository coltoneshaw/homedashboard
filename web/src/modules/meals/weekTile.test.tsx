import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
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
  {
    name: 'a Sunday, with no day before it in the week',
    at: '2026-12-27T19:00:00Z',
    rows: [
      ['Tonight', 'Not planned'],
      ['Mon, Dec 28', 'Chicken fajitas'],
      ['Tue, Dec 29', 'Crock pot pulled pork'],
      ['Wed, Dec 30', 'Pasta bake'],
      ['Thu, Dec 31', 'Leftovers'],
      ['Fri, Jan 1', 'Pizza and a movie'],
      ['Sat, Jan 2', 'Burgers with friends'],
    ],
  },
  {
    name: 'a Wednesday at the month end, running into the new year',
    at: '2026-12-30T19:00:00Z',
    rows: [
      ['Tonight', 'Pasta bake'],
      ['Thu, Dec 31', 'Leftovers'],
      ['Fri, Jan 1', 'Pizza and a movie'],
      ['Sat, Jan 2', 'Burgers with friends'],
      ['Sun, Jan 3', 'Not planned'],
      ['Mon, Jan 4', 'Chicken fajitas'],
      ['Tue, Jan 5', 'Crock pot pulled pork'],
    ],
  },
];

/**
A tile with room for three rows and the "+N more" line, as fitting.test.tsx lays one out.
*/
function roomForThree() {
  const room = 3 * 40 + 24;
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(room);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    const height = this.dataset['more'] === undefined ? 40 : 24;
    return { top: 0, bottom: place < 0 ? room : place * 40 + height, height } as DOMRect;
  });
}

function showTile(at: string) {
  renderModule(host, {
    at: '/week',
    beside: [mealsModule],
    api: { 'GET /session': () => session({ serverTime: at }) },
  });
}

// The tile's rows: the weekday and the dinner on each.
function tileRows() {
  return screen
    .getAllByText(/^(Tonight|Mon|Tue|Wed|Thu|Fri|Sat|Sun)$/)
    .map((day) => [day.textContent, day.nextElementSibling?.textContent]);
}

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

afterEach(() => {
  vi.restoreAllMocks();
});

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

  it('lists the same days in the same order on the tile, tonight first', async () => {
    showTile('2026-12-30T19:00:00Z');
    // The household's clock comes with the session: until then the tile is on the default day.
    await waitFor(() => {
      expect(tileRows()[0]).toEqual(['Tonight', 'Pasta bake']);
    });
    expect(tileRows()).toEqual([
      ['Tonight', 'Pasta bake'],
      ['Thu', 'Leftovers'],
      ['Fri', 'Pizza and a movie'],
      ['Sat', 'Burgers with friends'],
      ['Sun', 'Not planned'],
      ['Mon', 'Chicken fajitas'],
      ['Tue', 'Crock pot pulled pork'],
    ]);
  });

  it('opens the sheet from "+N more", over the page', async () => {
    roomForThree();
    showTile('2026-12-14T19:00:00Z');
    const more = await screen.findByRole('button', { name: /more/ });
    expect(tileRows()).toEqual([
      ['Tonight', 'Chicken fajitas'],
      ['Tue', 'Crock pot pulled pork'],
      ['Wed', 'Pasta bake'],
    ]);
    expect(more).toHaveTextContent('+4 more');
    await userEvent.click(more);
    expect(await screen.findByRole('dialog', { name: /Dinners this week/ })).toBeVisible();
  });

  it.each([
    {
      name: 'tonight, on a Sunday',
      at: '2026-12-27T19:00:00Z',
      label: 'Plan a dinner for tonight',
      picker: 'Pick a dinner for Sun',
    },
    {
      name: 'a later day',
      at: '2026-12-14T19:00:00Z',
      label: 'Plan a dinner for Sun',
      picker: 'Pick a dinner for Sun',
    },
  ])("plans $name from the tile's row", async ({ at, label, picker }) => {
    showTile(at);
    await userEvent.click(await screen.findByRole('button', { name: label }));
    expect(await screen.findByRole('dialog', { name: picker })).toBeVisible();
  });

  it('opens the sheet from the expand and leaves the page where it is', async () => {
    showTile('2026-12-16T19:00:00Z');
    await userEvent.click(
      await screen.findByRole('button', { name: 'Open Dinners this week full screen' }),
    );
    expect(await screen.findByRole('dialog', { name: /Dinners this week/ })).toBeVisible();
    expect(
      screen.queryByText('No page of this module is at this address.'),
    ).not.toBeInTheDocument();
  });
});
