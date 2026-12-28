import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useLocation } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useQueryClient } from '@tanstack/react-query';
import { renderUi, refuse, stubApi } from '@/test/renderUi';
import {
  choreJobs,
  choreTripWeek,
  choreTrips,
  moduleEntry,
  moduleList,
  person,
  session,
  themes,
} from '@/test/wireFixtures';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { App } from './App';

const KID = 3;
const family = [
  person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
  person({ id: KID, name: 'Fi', color: '#9be7b8', role: 'kid', hasPin: true, leftCount: 0 }),
];

type Who = 'parent' | 'kid' | 'wall';

const sessionOf: Record<Who, () => ReturnType<typeof session>> = {
  parent: () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
  kid: () => session({ kind: 'pin', canAdmin: false, personId: KID, role: 'kid' }),
  wall: () => session({ kind: 'device', deviceKind: 'wall', canAdmin: false }),
};

/**
A wall with a parent signed in, on Chores' travel page: only a parent may
open it, and its two reads answer 403 to anyone else. `refused` lists every
read that went out as someone who may not.
*/
function parentOnTravel() {
  /** How GET /modules answers: as it should, with a 500, or never. */
  type Pages = 'answer' | 'refuse' | 'hang';
  const wall = { who: 'parent' as Who, refused: [] as string[], pages: 'answer' as Pages };
  const parentsOnly =
    <T,>(read: string, answer: () => T) =>
    () => {
      if (wall.who === 'parent') return answer();
      wall.refused.push(read);
      return refuse(403, 'Parents only.');
    };
  stubApi({
    'GET /session': () => sessionOf[wall.who](),
    'GET /modules': () => {
      if (wall.pages === 'refuse') return refuse(500, 'The server is down.');
      if (wall.pages === 'hang') return new Promise<never>(() => undefined);
      return moduleList({
        modules: [
          moduleEntry({ id: 'today', name: 'Today', isCore: true, pages: ['/today'] }),
          moduleEntry({
            pages: wall.who === 'parent' ? ['/chores', '/chores/travel'] : ['/chores'],
          }),
        ],
      });
    },
    'GET /people': () => ({ people: family }),
    'GET /themes': () => themes({ themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /chores/trips': parentsOnly('trips', () => choreTrips({ trips: [] })),
    'GET /chores/trips/week': parentsOnly('week', () => choreTripWeek()),
    'GET /chores/jobs': () => choreJobs({ jobs: [] }),
    'POST /session/pin': () => {
      wall.who = 'kid';
      return sessionOf.kid();
    },
    'DELETE /session/pin': () => {
      wall.who = 'wall';
      return new Response(null, { status: 204 });
    },
  });
  return wall;
}

/*
The server's five idle minutes run out: the session's next answer is the bare
wall's, with nothing on the screen done.
*/
function Lapses({ runOut }: { runOut: () => void }) {
  const client = useQueryClient();
  return (
    <button
      type="button"
      onClick={() => {
        runOut();
        void client.invalidateQueries({ queryKey: qk.session.all() });
      }}
    >
      Time runs out
    </button>
  );
}

/**
Fi signing in by her PIN over the parent: the session the server answers is
all the screen hears.
*/
function FiSignsIn() {
  const client = useQueryClient();
  return (
    <button
      type="button"
      onClick={() => {
        void api('POST /session/pin', { body: { personId: KID, pin: '2580' } }).then((now) => {
          client.setQueryData(qk.session.all(), now);
        });
      }}
    >
      Fi signs in
    </button>
  );
}

function Where() {
  return <p>{`At ${useLocation().pathname}`}</p>;
}

const dock = () => within(screen.getByRole('navigation', { name: 'Screens' }));

describe('a page the next reader may not open', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it.each([
    {
      way: 'the session runs out',
      change: async () => {
        await userEvent.click(screen.getByRole('button', { name: 'Time runs out' }));
      },
    },
    {
      way: 'the parent signs out',
      change: async () => {
        await userEvent.click(dock().getByRole('button', { name: 'Done' }));
      },
    },
    {
      way: 'a kid signs in over the parent',
      change: async () => {
        await userEvent.click(screen.getByRole('button', { name: 'Fi signs in' }));
      },
    },
  ])('is left for Today when $way, with nothing asked as them', async ({ change }) => {
    const wall = parentOnTravel();
    renderUi(
      <>
        <Where />
        <Lapses
          runOut={() => {
            wall.who = 'wall';
          }}
        />
        <FiSignsIn />
        <App />
      </>,
      { route: '/chores/travel' },
    );
    expect(await screen.findByRole('heading', { name: 'Travel' })).toBeVisible();
    await change();
    expect(await screen.findByText('At /today')).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('alert')).toBeNull();
    });
    expect(wall.refused).toEqual([]);
  });
});

describe('the pages of the next reader', () => {
  beforeEach(() => {
    localStorage.clear();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it.each([
    { pages: 'refuse' as const, way: 'refused' },
    { pages: 'hang' as const, way: 'never answered' },
  ])('say so with Try again while they are $way, never a blank screen', async ({ pages }) => {
    const wall = parentOnTravel();
    renderUi(
      <>
        <Lapses
          runOut={() => {
            wall.who = 'wall';
            wall.pages = pages;
          }}
        />
        <App />
      </>,
      { route: '/chores/travel', isServerless: false },
    );
    expect(await screen.findByRole('heading', { name: 'Travel' })).toBeVisible();
    // Only the clock the waits run on: React's own scheduling stays real.
    const fakeClock = () => {
      vi.useFakeTimers({ shouldAdvanceTime: true, toFake: ['setTimeout', 'setInterval'] });
    };
    // A refusal is at once, and the clock is real until then: a fake one fires
    // every timer due at once, an order no browser keeps.
    if (pages === 'hang') fakeClock();
    await userEvent.click(screen.getByRole('button', { name: 'Time runs out' }));
    if (pages === 'hang') await vi.advanceTimersByTimeAsync(15_000);
    expect(await screen.findByText('Could not load the screens')).toBeVisible();
    if (pages === 'refuse') fakeClock();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
    // It asks again by itself, and says so all the while.
    await vi.advanceTimersByTimeAsync(31_000);
    expect(screen.getByText('Could not load the screens')).toBeVisible();
    expect(screen.queryByRole('main', { name: 'Loading' })).toBeNull();
    // The server is back: the screen is too, with nothing asked as the wall
    // that only a parent may read.
    wall.pages = 'answer';
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    // An ask that never answered is still on its way, and Try again waits on
    // it: the next ask by itself is answered.
    await vi.advanceTimersByTimeAsync(31_000);
    await waitFor(() => {
      expect(screen.queryByText('Could not load the screens')).toBeNull();
    });
    expect(wall.refused).toEqual([]);
  });
});
