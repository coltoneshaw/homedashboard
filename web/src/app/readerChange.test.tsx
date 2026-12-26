import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useLocation, useNavigate } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { useQueryClient } from '@tanstack/react-query';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleList, person, session } from '@/test/wireFixtures';
import type { Module, ModuleList } from '@/lib/wire';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { App } from './App';

const KID = 3;
const family = [
  person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
  person({ id: KID, name: 'Fi', color: '#9be7b8', role: 'kid', hasPin: true, leftCount: 0 }),
];

type Who = 'wall' | 'kid';

/**
The manifest as the server sends it: Admin's page goes to the bare wall and to a
parent, never to a signed-in kid, and so does the Everyone's day tile.
*/
function manifestFor(who: Who): ModuleList {
  const module = { about: '', isEnabled: true, isCore: false };
  const every = moduleList().widgets;
  return moduleList({
    widgets: who === 'wall' ? every : every.filter((id) => id !== 'calendar.day'),
    modules: [
      { ...module, id: 'today', name: 'Today', isCore: true, pages: ['/today'] },
      {
        ...module,
        id: 'admin',
        name: 'Admin',
        isCore: true,
        pages: who === 'wall' ? ['/admin/*'] : [],
      },
    ],
  });
}

/**
A wall whose reader changes with a PIN, a face or Done. `manifestReads` counts
every ask for the manifest, so a test can tell it was fetched again.
*/
function wallServer() {
  const wall = {
    who: 'wall' as Who,
    manifestReads: 0,
    // While set, the manifest is held back until `release` is called.
    isHeld: false,
    release: (): void => undefined,
  };
  stubApi({
    'GET /session': () =>
      session(
        wall.who === 'kid'
          ? { kind: 'pin', canAdmin: false, personId: KID, role: 'kid' }
          : { kind: 'device', deviceKind: 'wall', canAdmin: false },
      ),
    'GET /modules': () => {
      wall.manifestReads += 1;
      const answer = manifestFor(wall.who);
      if (!wall.isHeld) return answer;
      return new Promise<{ modules: Module[]; widgets: string[] }>((resolve) => {
        wall.release = () => {
          resolve(answer);
        };
      });
    },
    'GET /people': () => ({ people: family }),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'POST /session/pin': () => {
      wall.who = 'kid';
      return session({ kind: 'pin', canAdmin: false, personId: KID, role: 'kid' });
    },
    'POST /session/face': () => {
      wall.who = 'kid';
      return session({ kind: 'pin', canAdmin: false, personId: KID, role: 'kid' });
    },
    'DELETE /session/pin': () => {
      wall.who = 'wall';
      return new Response(null, { status: 204 });
    },
  });
  return wall;
}

/*
No screen links to /admin on this branch, so these buttons go where a typed address would.
*/
function Goto() {
  const go = useNavigate();
  return ['/admin', '/today'].map((to) => (
    <button
      key={to}
      type="button"
      onClick={() => {
        void go(to);
      }}
    >
      {`Go to ${to}`}
    </button>
  ));
}

/**
Fi signing in from beside the page, not by a pad (Admin has no dock): the
session the server answers is all the screen hears.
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
/**
Finds in the page's dock: the frame drawn while the pages are on their way
has no page in its dock, and gives way to the page's own.
*/
const findInDock = (...query: Parameters<ReturnType<typeof dock>['getByRole']>) =>
  waitFor(() => {
    expect(dock().getAllByRole('link').length).toBeGreaterThan(0);
    return dock().getByRole(...query);
  });
const notFound = () => screen.queryByRole('heading', { name: 'Page not found' });

const signIns = [
  {
    name: 'a PIN',
    hasPin: true,
    signIn: async () => {
      await userEvent.click(await findInDock('button', { name: 'Fi' }));
      const pad = await screen.findByRole('dialog', { name: "Fi's PIN" });
      for (const digit of '2580')
        await userEvent.click(within(pad).getByRole('button', { name: digit }));
      await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    },
  },
  {
    name: 'their face',
    hasPin: false,
    signIn: async () => {
      await userEvent.click(await findInDock('button', { name: 'Fi' }));
    },
  },
];

describe('the manifest follows the reader', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it.each(signIns)(
    'a kid signing in by $name loses Admin’s page, and signing out brings it back',
    async ({ signIn, hasPin }) => {
      family[1] = person({
        id: KID,
        name: 'Fi',
        color: '#9be7b8',
        role: 'kid',
        hasPin,
        leftCount: 0,
      });
      const wall = wallServer();
      // The shell builds its routes from the manifest: /admin is a page only while it is listed.
      renderUi(
        <>
          <Goto />
          <App />
        </>,
        { route: '/today' },
      );
      await findInDock('button', { name: 'Fi' });
      await waitFor(() => {
        expect(wall.manifestReads).toBeGreaterThan(0);
      });

      await userEvent.click(screen.getByRole('button', { name: 'Go to /admin' }));
      await waitFor(() => {
        expect(notFound()).toBeNull();
      });
      await userEvent.click(screen.getByRole('button', { name: 'Go to /today' }));
      let reads = wall.manifestReads;
      await signIn();
      await waitFor(() => {
        expect(wall.manifestReads).toBeGreaterThan(reads);
      });
      await userEvent.click(screen.getByRole('button', { name: 'Go to /admin' }));
      expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeVisible();

      await userEvent.click(screen.getByRole('link', { name: 'Go to Today' }));
      reads = wall.manifestReads;
      await userEvent.click(await findInDock('button', { name: 'Done' }));
      await waitFor(() => {
        expect(wall.manifestReads).toBeGreaterThan(reads);
      });
      await userEvent.click(screen.getByRole('button', { name: 'Go to /admin' }));
      await waitFor(() => {
        expect(notFound()).toBeNull();
      });
    },
  );
});

describe('the dock while a new reader’s pages are on their way', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('never offers a kid Admin, and offers their own pages at once the next time', async () => {
    family[1] = person({
      id: KID,
      name: 'Fi',
      color: '#9be7b8',
      role: 'kid',
      hasPin: true,
      leftCount: 0,
    });
    const wall = wallServer();
    renderUi(<App />, { route: '/today' });
    expect(await findInDock('link', { name: 'Admin' })).toBeVisible();
    const signIn = async () => {
      await userEvent.click(await findInDock('button', { name: 'Fi' }));
      const pad = await screen.findByRole('dialog', { name: "Fi's PIN" });
      for (const digit of '2580')
        await userEvent.click(within(pad).getByRole('button', { name: digit }));
      await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    };

    wall.isHeld = true;
    await signIn();
    // Fi's pages are not known yet: the dock is the bare wall's own, which anyone standing
    // there had seen (the server decides what a link opens). It never shows what a parent was sent.
    expect(dock().getByRole('link', { name: 'Admin' })).toBeVisible();
    wall.release();
    // Fi's own answer swaps in place: a kid is never left offered Admin.
    await waitFor(() => {
      expect(dock().queryByRole('link', { name: 'Admin' })).toBeNull();
    });
    expect(await findInDock('link', { name: 'Today' })).toBeVisible();

    await userEvent.click(dock().getByRole('button', { name: 'Done' }));
    expect(await findInDock('link', { name: 'Admin' })).toBeVisible();

    // The second time, what the server said to Fi is drawn while it is asked again.
    await signIn();
    expect(dock().getByRole('link', { name: 'Today' })).toBeVisible();
    expect(dock().queryByRole('link', { name: 'Admin' })).toBeNull();
    wall.release();
  });
});

describe('a page the new reader may not open', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('goes to Today when a kid signs in on Admin, and a page typed later is Page not found', async () => {
    family[1] = person({
      id: KID,
      name: 'Fi',
      color: '#9be7b8',
      role: 'kid',
      hasPin: true,
      leftCount: 0,
    });
    wallServer();
    renderUi(
      <>
        <Goto />
        <Where />
        <FiSignsIn />
        <App />
      </>,
      { route: '/admin' },
    );
    expect(await screen.findByRole('heading', { name: 'Admin needs a parent' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Fi signs in' }));
    expect(await screen.findByText('At /today')).toBeVisible();
    expect(notFound()).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Go to /admin' }));
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeVisible();
  });

  it('draws Admin afresh for a kid with nothing saved, then goes to Today', async () => {
    const wall = wallServer();
    renderUi(
      <>
        <Where />
        <FiSignsIn />
        <App />
      </>,
      { route: '/admin' },
    );
    expect(await screen.findByRole('heading', { name: 'Admin needs a parent' })).toBeVisible();
    // A parent had started on the PIN when Fi signed in.
    for (const digit of '25') await userEvent.click(screen.getByRole('button', { name: digit }));
    expect(screen.getByText('2 digits typed')).toBeInTheDocument();
    wall.isHeld = true;
    await userEvent.click(screen.getByRole('button', { name: 'Fi signs in' }));
    // Fi's list is on its way and none was kept for her: what the page held
    // for whoever was here is not drawn for her.
    await waitFor(() => {
      expect(screen.queryByText('2 digits typed')).toBeNull();
    });
    wall.release();
    expect(await screen.findByText('At /today')).toBeVisible();
  });

  it('stays on a page the new reader may open', async () => {
    family[1] = person({
      id: KID,
      name: 'Fi',
      color: '#9be7b8',
      role: 'kid',
      hasPin: true,
      leftCount: 0,
    });
    wallServer();
    renderUi(
      <>
        <Where />
        <App />
      </>,
      { route: '/today' },
    );
    await userEvent.click(await findInDock('button', { name: 'Fi' }));
    const pad = await screen.findByRole('dialog', { name: "Fi's PIN" });
    for (const digit of '2580')
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    expect(await findInDock('button', { name: 'Signed in: Fi' })).toBeVisible();
    expect(screen.getByText('At /today')).toBeVisible();
  });
});

describe('the tiles follow the reader', () => {
  it('drops a tile the wall was sent and the kid is not, once the kid signs in', async () => {
    wallServer();
    renderUi(<App />, { route: '/today' });
    const day = { name: "Open Everyone's day full screen" };
    expect(await screen.findByRole('button', day)).toBeVisible();
    await userEvent.click(await findInDock('button', { name: 'Fi' }));
    const pad = await screen.findByRole('dialog', { name: "Fi's PIN" });
    for (const digit of '2580')
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    expect(await findInDock('button', { name: 'Signed in: Fi' })).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('button', day)).toBeNull();
    });
  });
});
