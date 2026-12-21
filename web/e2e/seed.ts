import { execFileSync } from 'node:child_process';
import { request } from '@playwright/test';
import { family, pins } from './family';

/**
Fills the scratch database with the sample family before the first test and
keeps the device token the seed prints, so a test can enrol its browser. It
runs after the server is up, so the tables are there. With no binary (a run
against a server someone else started) it does nothing, and `wall` tests
need E2E_DEVICE_TOKEN given.
*/
export default async function seed() {
  const binary = process.env['E2E_BIN'];
  if (!binary || process.env['E2E_BASE_URL']) return;
  const printed = execFileSync(binary, ['seed'], {
    env: { ...process.env, DATABASE_URL: process.env['E2E_DATABASE_URL'] ?? '' },
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  const token = /hdd_[\w-]+/.exec(printed)?.[0];
  if (!token) throw new Error('the seed did not print a device token');
  process.env['E2E_DEVICE_TOKEN'] = token;
  await renameFamily(token);
}

/**
The binary's seed is the household's sample family, and no spec or
screenshot should carry those names. Once the server is up, a parent's
session renames the four people, in household order, to the fixture family.
*/
async function renameFamily(token: string) {
  const baseURL =
    process.env['E2E_BASE_URL'] ?? `http://${process.env['E2E_ADDR'] ?? '127.0.0.1:8180'}`;
  const api = await request.newContext({ baseURL });
  try {
    const enrolled = await api.post('/api/v1/session/device', { data: { token } });
    if (!enrolled.ok()) throw new Error('the seed device did not enrol');
    const signedIn = await api.post('/api/v1/session/pin', { data: { pin: pins.parent } });
    if (!signedIn.ok()) throw new Error("the seed parent's PIN did not sign in");
    const listed = await api.get('/api/v1/people');
    const people = ((await listed.json()) as { people: { id: number; sortOrder: number }[] })
      .people;
    people.sort((a, b) => a.sortOrder - b.sortOrder);
    if (people.length !== family.length) {
      throw new Error(`expected ${family.length} seeded people, got ${people.length}`);
    }
    for (const [index, person] of people.entries()) {
      const wanted = family[index];
      if (!wanted) continue;
      const done = await api.put(`/api/v1/people/${person.id}`, {
        data: {
          name: wanted.name,
          initial: wanted.initial,
          color: wanted.color,
          role: wanted.role,
          sortOrder: person.sortOrder,
          active: true,
        },
      });
      if (!done.ok()) throw new Error(`renaming person ${index + 1} failed: ${done.status()}`);
    }
  } finally {
    await api.dispose();
  }
}
