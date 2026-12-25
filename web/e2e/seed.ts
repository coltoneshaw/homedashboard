import { execFileSync } from 'node:child_process';
import { request } from '@playwright/test';
import { MORNING } from './clock';
import { family, pins } from './family';

/**
Fills the scratch database with the sample family before the first test. The
seed prints a one-use enroll code; this redeems it once and keeps the device
token the server sets in the `hd_device` cookie as E2E_DEVICE_TOKEN, so a test
can put that cookie on its browser. It runs after the server is up, so the
tables are there. With no binary (a run against a server someone else
started) it does nothing, and `wall` tests need E2E_DEVICE_TOKEN given.
*/
export default async function seed() {
  const binary = process.env['E2E_BIN'];
  if (!binary || process.env['E2E_BASE_URL']) return;
  const printed = execFileSync(binary, ['seed'], {
    env: {
      ...process.env,
      DATABASE_URL: process.env['E2E_DATABASE_URL'] ?? '',
      APP_ENV: 'test',
      CLOCK_FIXED: MORNING,
    },
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  const code = /hde_[\w-]+/.exec(printed)?.[0];
  if (!code) throw new Error('the seed did not print an enroll code');
  const baseURL =
    process.env['E2E_BASE_URL'] ?? `http://${process.env['E2E_ADDR'] ?? '127.0.0.1:8180'}`;
  process.env['E2E_DEVICE_TOKEN'] = await enrollAndTrim(baseURL, code);
}

/**
The binary's seed already uses the house personas (Alex, Jo, Fi and Wren). The
browser tests run with three, so once the server is up a parent's session sets
every person after the first `family.length` inactive. Wren stays inactive.
It answers the device token the enroll code earned.
*/
export async function enrollAndTrim(baseURL: string, code: string): Promise<string> {
  const api = await request.newContext({ baseURL });
  try {
    const enrolled = await api.post('/api/v1/session/device', {
      data: { token: code },
    });
    if (!enrolled.ok()) throw new Error('the seed device did not enroll');
    const { cookies } = await api.storageState();
    const cookie = cookies.find((c) => c.name === 'hd_device');
    if (!cookie) throw new Error('enrolling set no device token');
    const signedIn = await api.post('/api/v1/session/pin', {
      data: { pin: pins.parent },
    });
    if (!signedIn.ok()) throw new Error("the seed parent's PIN did not sign in");
    const listed = await api.get('/api/v1/people');
    const people = (
      (await listed.json()) as {
        people: {
          id: number;
          name: string;
          initial: string;
          color: string;
          role: string;
          sortOrder: number;
        }[];
      }
    ).people;
    people.sort((a, b) => a.sortOrder - b.sortOrder);
    if (people.length < family.length) {
      throw new Error(`expected at least ${family.length} seeded people, got ${people.length}`);
    }
    for (const [index, person] of people.entries()) {
      if (index < family.length) continue;
      const { id, name, initial, color, role, sortOrder } = person;
      const done = await api.put(`/api/v1/people/${id}`, {
        data: { name, initial, color, role, sortOrder, active: false },
      });
      if (!done.ok()) throw new Error(`deactivating person ${index + 1} failed: ${done.status()}`);
    }
    return cookie.value;
  } finally {
    await api.dispose();
  }
}
