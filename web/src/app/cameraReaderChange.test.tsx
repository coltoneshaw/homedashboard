import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { house, houseCamera, moduleEntry, person, session, themes } from '@/test/wireFixtures';
import type { Module } from '@/lib/wire';
import { App } from './App';

const KID = 3;
const family = [
  person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
  person({ id: KID, name: 'Fi', color: '#9be7b8', role: 'kid', hasPin: true, leftCount: 0 }),
];

const manifest: { modules: Module[]; widgets: string[] } = {
  widgets: ['house.lights', 'house.scenes', 'house.speakers', 'house.cameras', 'house.around'],
  modules: [
    moduleEntry({
      id: 'today',
      name: 'Today',
      about: '',
      isEnabled: true,
      isCore: true,
      pages: ['/today'],
    }),
    moduleEntry({
      id: 'house',
      name: 'House',
      about: '',
      isEnabled: true,
      isCore: false,
      pages: ['/house'],
    }),
  ],
};

/**
A wall whose reader changes with a PIN. Each picture it sends is a different
size, and the second is held back until `release`, so a test can look at the
screen between the reader changing and the next reader's picture arriving.
*/
function wallServer() {
  const wall = {
    isKid: false,
    pictures: 0,
    release: (): void => undefined,
  };
  const held = new Promise<void>((done) => {
    wall.release = done;
  });
  stubApi({
    'GET /session': () =>
      session(
        wall.isKid
          ? { kind: 'pin', canAdmin: false, personId: KID, role: 'kid' }
          : { kind: 'device', deviceKind: 'wall', canAdmin: false },
      ),
    'GET /modules': () => manifest,
    'GET /people': () => ({ people: family }),
    'GET /themes': () => themes({ themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /house': () =>
      house({ cameras: [houseCamera({ id: 'camera.driveway', name: 'Driveway' })] }),
    'GET /house/cameras/{id}/snapshot': async () => {
      wall.pictures += 1;
      if (wall.pictures > 1) await held;
      return new Blob([new Uint8Array(wall.pictures)], { type: 'image/jpeg' });
    },
    'POST /session/pin': () => {
      wall.isKid = true;
      return session({ kind: 'pin', canAdmin: false, personId: KID, role: 'kid' });
    },
  });
  return wall;
}

const made: string[] = [];
const revoked: string[] = [];

beforeEach(() => {
  localStorage.clear();
  made.length = 0;
  revoked.length = 0;
  URL.createObjectURL = () => {
    const url = `blob:picture-${String(made.length)}`;
    made.push(url);
    return url;
  };
  URL.revokeObjectURL = (url) => {
    revoked.push(url);
  };
});

describe('a camera picture when the reader changes', () => {
  it('stays the wall’s own until the next reader’s picture comes, then its address is revoked', async () => {
    const wall = wallServer();
    renderUi(<App />, { route: '/house' });
    const first = await screen.findByRole('img', { name: 'Driveway' });
    expect(first).toHaveAttribute('src', made[0]);

    const dock = within(await screen.findByRole('navigation', { name: 'Screens' }));
    await userEvent.click(await dock.findByRole('button', { name: 'Fi' }));
    const pad = await screen.findByRole('dialog', { name: "Fi's PIN" });
    for (const digit of '2580') {
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    }
    await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));

    // The second picture is held. What was on screen is the bare wall's own, which
    // anyone standing there had seen; Fi's replaces it when it comes.
    await waitFor(() => {
      expect(wall.pictures).toBeGreaterThan(1);
    });

    wall.release();
    const second = await screen.findByRole('img', { name: 'Driveway' });
    await waitFor(() => {
      expect(second).toHaveAttribute('src', made.at(-1));
    });
    expect(made.length).toBeGreaterThan(1);
    expect(revoked).toContain(made[0]);
  });
});
