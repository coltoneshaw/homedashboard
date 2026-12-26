import { spawn, type ChildProcess } from 'node:child_process';
import { mainAddress } from './clock';
import { enrollAndTrim } from './seed';

// A server standing on another day, for the layout guard's other days: the
// binary seeds its own database (E2E_DAY_DATABASE_URL, which make creates and
// drops) at that day, serves it on a port of this run's own, and the device is
// enrolled and the family trimmed as globalSetup does for the main server.
// One day at a time: the next day seeds the same database again.

const binary = process.env['E2E_BIN'] ?? '';
const host = mainAddress.slice(0, mainAddress.lastIndexOf(':'));
const mainPort = Number(mainAddress.slice(mainAddress.lastIndexOf(':') + 1));
// A hundred past the restart proxy (restart.ts): with WORKER set, worker N's
// day server is 9800 + N, a range no other worker uses.
const DAY_OFFSET = 400;
const address = `${host}:${mainPort + DAY_OFFSET}`;
export const dayURL = `http://${address}`;

function environmentAt(now: string) {
  return {
    ...process.env,
    DATABASE_URL: process.env['E2E_DAY_DATABASE_URL'] ?? '',
    LISTEN_ADDR: address,
    PUBLIC_URL: dayURL,
    APP_ENV: 'test',
    CLOCK_FIXED: now,
    MIGRATE_ON_START: 'true',
    DRAIN_DELAY: '0',
  };
}

function seedAt(now: string): Promise<string> {
  return new Promise((resolve, reject) => {
    const run = spawn(binary, ['seed', '--reset', '--database', process.env['E2E_DAY_DB'] ?? ''], {
      stdio: ['ignore', 'pipe', 'pipe'],
      env: environmentAt(now),
    });
    let said = '';
    const keep = (chunk: Buffer) => {
      said += chunk.toString();
    };
    run.stdout.on('data', keep);
    run.stderr.on('data', keep);
    run.once('error', reject);
    run.once('exit', (status) => {
      const code = /hde_[\w-]+/.exec(said)?.[0];
      if (status === 0 && code) resolve(code);
      else reject(new Error(`seeding at ${now} failed (${String(status)}):\n${said.slice(-2000)}`));
    });
  });
}

async function isUp(server: ChildProcess, said: () => string) {
  for (let attempt = 0; attempt < 300; attempt++) {
    if (server.exitCode !== null) break;
    try {
      const health = await fetch(`${dayURL}/api/v1/health`);
      if (health.ok) return;
    } catch {
      // Not listening yet.
    }
    await new Promise((resolve) => setTimeout(resolve, 200));
  }
  throw new Error(`the day server did not come up:\n${said()}`);
}

/**
Seeds and starts a server at `now`. It answers the device token for the
browser and a stop that waits for the server to exit.
*/
export async function startDay(now: string): Promise<{ token: string; stop: () => Promise<void> }> {
  if (!binary || !process.env['E2E_DAY_DATABASE_URL'] || !process.env['E2E_DAY_DB'])
    throw new Error(
      'the day server needs E2E_BIN, E2E_DAY_DATABASE_URL and E2E_DAY_DB: run it with make ui-e2e',
    );
  const code = await seedAt(now);
  let said = '';
  const server = spawn(binary, ['serve'], {
    stdio: ['ignore', 'pipe', 'pipe'],
    env: environmentAt(now),
  });
  const keep = (chunk: Buffer) => {
    said = (said + chunk.toString()).slice(-2000);
  };
  server.stdout.on('data', keep);
  server.stderr.on('data', keep);
  const stop = async () => {
    if (server.exitCode !== null) return;
    const exited = new Promise((resolve) => server.once('exit', resolve));
    server.kill('SIGTERM');
    await exited;
  };
  try {
    await isUp(server, () => said);
    return { token: await enrollAndTrim(dayURL, code), stop };
  } catch (error) {
    await stop();
    throw error;
  }
}
