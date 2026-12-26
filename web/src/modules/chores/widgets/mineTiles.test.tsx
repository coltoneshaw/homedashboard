import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { ChorePerson } from '@/lib/wire';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { renderModule, refuse } from '@/test/renderUi';
import { choreFamily, chorePerson, choreTickResult, choresBoard } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { choresModule } from '../module';

// Jo is 2, Fi is 3 and Wren is 4 in the seed family; Wren is hidden from the race.
function tileModule(widget: string, size: TileSize, personId: number) {
  function Harness() {
    return (
      <BoardPage
        board="tilehost"
        title="Host"
        personId={personId}
        defaults={[{ id: widget, widget, size }]}
      />
    );
  }
  return defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [{ path: '/host', Component: Harness }],
  });
}

type Options = Omit<Parameters<typeof renderModule>[1], 'at' | 'beside'>;

function show(widget: string, size: TileSize, personId: number, options: Options) {
  return renderModule(tileModule(widget, size, personId), {
    ...options,
    at: '/host',
    beside: [choresModule],
  });
}

const JOBS = 'chores.mine';
const STARS = 'chores.stars';

const race = () =>
  choresBoard({
    family: choreFamily({}),
    people: [
      chorePerson({
        personId: 2,
        starsThisWeek: 4,
        place: 2,
        starsLastWeek: 6,
        leftThisWeek: 3,
        leftStars: 5,
      }),
      chorePerson({ personId: 3, starsThisWeek: 6, place: 1 }),
    ],
  });

const withDone = () => {
  const { items } = choresHousehold();
  const done = { ...items.bins, isDone: true, canUntick: true, tickId: 5 };
  return choresBoard({
    people: [chorePerson({ personId: 2, jobs: [items.feed, done], leftThisWeek: 1, leftStars: 1 })],
  });
};

describe('My jobs', () => {
  const rows: [string, TileSize, number, (string | RegExp)[], string[]][] = [
    ['1x1', '1x1', 2, ['left this week', 'Then: Take out the bins'], ["I'll do it"]],
    [
      '2x1',
      '2x1',
      2,
      ['2 left this week', 'Take out the bins', 'Water the plants'],
      ["I'll do it"],
    ],
    [
      '2x2',
      '2x2',
      2,
      ['3 of 4 done', 'Return the library books', 'Up to 4 more stars from my jobs this week.'],
      [],
    ],
    ['2x2 for Fi, with the week and month', '2x2', 3, ['Tidy the shed', 'Clean the car'], []],
  ];

  it.each(rows)('draws %s', async (_name, size, personId, shown, absent) => {
    show(JOBS, size, personId, { api: choresStubs() });
    for (const words of shown) {
      expect(await screen.findByText(words)).toBeVisible();
    }
    for (const words of absent) {
      expect(screen.queryByRole('button', { name: words })).toBeNull();
    }
  });

  it('ticks a job and takes a grab, as whoever is here', async () => {
    const asked: string[] = [];
    show(JOBS, '2x2', 2, {
      who: 'kid',
      personId: 2,
      api: {
        ...choresStubs(),
        'PUT /chores/jobs/{id}/done': ({ path }) => {
          asked.push(String(path['id']));
          return choreTickResult();
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Take out the bins/ }));
    await userEvent.click(screen.getByRole('button', { name: "I'll do it" }));
    await waitFor(() => {
      expect(asked).toEqual(['11', '14']);
    });
  });

  it.each([
    ['an open job', 'PUT /chores/jobs/{id}/done', /Feed the cat/],
    ['a done job', 'DELETE /chores/jobs/{id}/done', /Take out the bins/],
  ] as const)('sends one request for a double tap on %s', async (_name, route, job) => {
    let sent = 0;
    show(JOBS, '2x2', 2, {
      who: 'kid',
      personId: 2,
      api: {
        ...choresStubs(),
        'GET /chores': withDone,
        [route]: () => {
          sent += 1;
          return choreTickResult();
        },
      },
    });
    // The server is slow to answer, so the first tap is still pending at the second.
    const answer = fetch;
    vi.stubGlobal(
      'fetch',
      (...asked: Parameters<typeof fetch>) =>
        new Promise<Response>((resolve) =>
          setTimeout(() => {
            resolve(answer(...asked));
          }, 100),
        ),
    );
    const box = await screen.findByRole('checkbox', { name: job });
    fireEvent.click(box);
    fireEvent.click(box);
    await new Promise((resolve) => setTimeout(resolve, 300));
    expect(sent).toBe(1);
  });

  it("shows the server's refusal and nothing else", async () => {
    show(JOBS, '2x2', 2, {
      who: 'kid',
      personId: 3,
      api: {
        ...choresStubs(),
        'PUT /chores/jobs/{id}/done': () => refuse(403, 'That job is not yours to tick.'),
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Take out the bins/ }));
    expect(await screen.findByRole('alert')).toHaveTextContent('That job is not yours to tick.');
  });

  it('says so when the board cannot be read', async () => {
    show(JOBS, '2x1', 2, {
      api: { ...choresStubs(), 'GET /chores': () => refuse(500, 'Chores are unavailable.') },
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('Chores are unavailable.');
  });
});

/**
A person as a kid's reader gets them: stars and jobs, no place, change or weeks.
*/
const withoutLastWeek = ({ starsLastWeek: _last, ...rest }: ChorePerson): ChorePerson => rest;

const unplaced = (personId: number): ChorePerson => ({
  personId,
  starsThisWeek: 0,
  starsLastWeek: 0,
  doneSoFar: 0,
  dueSoFar: 0,
  leftThisWeek: 0,
  leftStars: 0,
  leftToday: 0,
  canTick: true,
  jobs: [],
});

describe('My stars', () => {
  const rows: [string, TileSize, number, string[]][] = [
    ['1x1, first, tied', '1x1', 2, ['1st this week', '5 ★ last week']],
    ['2x1, first, tied', '2x1', 2, ['1st this week', '5 stars last week', 'Up to 4 ★ more']],
  ];

  it.each(rows)('draws %s', async (_name, size, personId, shown) => {
    show(STARS, size, personId, { api: choresStubs() });
    for (const words of shown) {
      expect(await screen.findByText(words)).toBeVisible();
    }
  });

  it.each<TileSize>(['1x1', '2x1'])('draws only what is sent at %s', async (size) => {
    const { container } = show(STARS, size, 2, {
      api: { ...choresStubs(), 'GET /chores': race },
    });
    expect(await screen.findByText('2nd this week')).toBeVisible();
    expect(container).not.toHaveTextContent(/behind|could pass|Up \d+ on last week/);
  });

  // A kid's reader, the bare wall and a token are sent stars and no place, change or last place.
  it.each<TileSize>(['1x1', '2x1'])(
    'draws the stars and no place when none is sent, at %s',
    async (size) => {
      const { container } = show(STARS, size, 2, {
        api: {
          ...choresStubs(),
          'GET /chores': () =>
            choresBoard({
              people: [
                { ...unplaced(2), starsThisWeek: 4, starsLastWeek: 6 },
                { ...unplaced(3), starsThisWeek: 6 },
              ],
            }),
        },
      });
      expect(await screen.findAllByText('4')).not.toHaveLength(0);
      expect(container).not.toHaveTextContent(/1st|2nd|3rd|4th|0th|Place last week/);
    },
  );

  it('says it is the first week when there is no last week', async () => {
    show(STARS, '2x1', 2, {
      api: {
        ...choresStubs(),
        'GET /chores': () =>
          choresBoard({
            people: [
              { ...withoutLastWeek(unplaced(2)), starsThisWeek: 4 },
              { ...unplaced(3), starsThisWeek: 6 },
            ],
          }),
      },
    });
    expect(await screen.findByText('First week of stars')).toBeVisible();
  });

  it('never guesses a place for someone hidden from the race', async () => {
    const { container } = show(STARS, '2x1', 4, {
      api: choresStubs(),
    });
    expect(await screen.findByText('job left this week')).toBeVisible();
    expect(container).not.toHaveTextContent(/1st|2nd|3rd|4th|behind|last week/);
    expect(choresHousehold().board.people[2]?.starsThisWeek).toBeUndefined();
  });
});

describe('the done bar of My jobs', () => {
  it('draws the bar and the count in the head of the 2x2', async () => {
    show(JOBS, '2x2', 2, { api: choresStubs() });
    const bar = await screen.findByRole('progressbar', { name: '3 of 4 jobs done' });
    expect(bar).toHaveAttribute('aria-valuenow', '75');
  });

  it.each<[TileSize, number, string | null]>([
    ['2x2', 0, '2 left this week'],
    ['2x1', 4, '2 left this week'],
  ])('draws no bar at %s with dueSoFar %i', async (size, dueSoFar, words) => {
    show(JOBS, size, 2, {
      api: {
        ...choresStubs(),
        'GET /chores': () =>
          choresBoard({
            people: [chorePerson({ personId: 2, dueSoFar, doneSoFar: 0, leftThisWeek: 2 })],
          }),
      },
    });
    expect(await screen.findByText(words ?? '')).toBeVisible();
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
  });
});

describe('the left today line of My jobs', () => {
  it.each([
    [2, '2 left today'],
    [0, null],
  ])('with leftToday %i draws %s', async (leftToday, words) => {
    show(JOBS, '1x1', 2, {
      api: {
        ...choresStubs(),
        'GET /chores': () => choresBoard({ people: [chorePerson({ personId: 2, leftToday })] }),
      },
    });
    expect(await screen.findByText(/left this week|All done/)).toBeVisible();
    if (words) expect(screen.getByText(words)).toBeVisible();
    else expect(screen.queryByText(/left today/)).toBeNull();
  });
});

describe('My jobs when the server says the reader may not tick', () => {
  it('locks the rows with whose they are and sends nothing', async () => {
    const sent: string[] = [];
    const { board } = choresHousehold();
    show(JOBS, '2x1', 2, {
      api: {
        ...choresStubs(),
        'GET /chores': () => ({
          ...board,
          people: board.people.map((each) => ({ ...each, canTick: false })),
        }),
        'PUT /chores/jobs/{id}/done': ({ path }) => {
          sent.push(path['id'] ?? '');
          return choreTickResult();
        },
      },
    });
    const [row] = await screen.findAllByRole('checkbox', { name: /Feed the cat, .*'s job/ });
    if (!row) throw new Error('no locked row on screen');
    expect(row).toHaveAttribute('aria-disabled', 'true');
    await userEvent.click(row);
    expect(sent).toEqual([]);
  });
});
