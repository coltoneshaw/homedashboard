import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useNavigate } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { person, session } from '@/test/wireFixtures';
import type { Module } from '@/lib/wire';
import { App } from './App';

const KID = 3;
const family = [
  person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
  person({ id: KID, name: 'Fi', color: '#9be7b8', role: 'kid', hasPin: true, leftCount: 0 }),
];

type Who = 'wall' | 'kid';

/**
The manifest as the server sends it: Admin's page goes to the bare wall and to a
parent, never to a signed-in kid.
*/
function manifestFor(who: Who): { modules: Module[] } {
  const module = { about: '', isEnabled: true, isCore: false };
  return {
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
  };
}

/**
A wall whose reader changes with a PIN, a face or Done. `manifestReads` counts
every ask for the manifest, so a test can tell it was fetched again.
*/
function wallServer() {
  const wall = { who: 'wall' as Who, manifestReads: 0 };
  stubApi({
    'GET /session': () =>
      session(
        wall.who === 'kid'
          ? { kind: 'pin', canAdmin: false, personId: KID, role: 'kid' }
          : { kind: 'device', deviceKind: 'wall', canAdmin: false },
      ),
    'GET /modules': () => {
      wall.manifestReads += 1;
      return manifestFor(wall.who);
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

const dock = () => within(screen.getByRole('navigation', { name: 'Screens' }));
const notFound = () => screen.queryByRole('heading', { name: 'Page not found' });

const signIns = [
  {
    name: 'a PIN',
    hasPin: true,
    signIn: async () => {
      await userEvent.click(await dock().findByRole('button', { name: 'Fi' }));
      const pad = await screen.findByRole('dialog', { name: "Fi's PIN" });
      for (const digit of '2580')
        await userEvent.click(within(pad).getByRole('button', { name: digit }));
    },
  },
  {
    name: 'their face',
    hasPin: false,
    signIn: async () => {
      await userEvent.click(await dock().findByRole('button', { name: 'Fi' }));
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
      await dock().findByRole('button', { name: 'Fi' });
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

      await userEvent.click(screen.getByRole('link', { name: 'Back to the start' }));
      reads = wall.manifestReads;
      await userEvent.click(await dock().findByRole('button', { name: 'Done' }));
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
