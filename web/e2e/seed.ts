import { execFileSync } from 'node:child_process';

/**
Fills the scratch database with the sample family (Alex, Jo, Fi and Wren) before the first test and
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
}
