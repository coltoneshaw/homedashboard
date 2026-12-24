import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { house, person, session } from '@/test/wireFixtures';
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
    {
      id: 'today',
      name: 'Today',
      about: '',
      isEnabled: true,
      isCore: true,
      pages: ['/today'],
    },
    {
      id: 'house',
      name: 'House',
      about: '',
      isEnabled: true,
      isCore: false,
      pages: ['/house'],
    },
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
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /house': () => house({ cameras: [{ id: 'camera.driveway', name: 'Driveway' }] }),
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
  it('is gone, and its address revoked, before the next reader’s picture comes', async () => {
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

    // The second picture is held: what shows now is nothing of the last reader's.
    await waitFor(() => {
      expect(wall.pictures).toBeGreaterThan(1);
    });
    await waitFor(() => {
      expect(screen.queryByRole('img', { name: 'Driveway' })).toBeNull();
    });
    expect(revoked).toContain(made[0]);
    expect(made).toHaveLength(1);

    wall.release();
    const second = await screen.findByRole('img', { name: 'Driveway' });
    expect(second).toHaveAttribute('src', made[1]);
    expect(made).toHaveLength(2);
  });
});
