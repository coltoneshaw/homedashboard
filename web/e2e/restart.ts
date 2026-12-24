import { spawn, type ChildProcess } from 'node:child_process';
import http from 'node:http';
import net from 'node:net';
import { MORNING, mainAddress } from './clock';

// A server of its own and a small proxy in front of it, for the specs that
// play a new version on an open screen, as the try-out does behind its
// ingress: the stream ends, the proxy answers 502 while the server is down (a
// browser gives up on an EventSource for good after one), then a server with
// a new version answers. Both are on ports of this run's own, so the shared
// servers are never restarted. The proxy plays the new version by
// adding "-next" to the version the server says once it is back, on the
// stream, on health and in the page.

export const binary = process.env['E2E_BIN'];
const host = mainAddress.slice(0, mainAddress.lastIndexOf(':'));
const mainPort = Number(mainAddress.slice(mainAddress.lastIndexOf(':') + 1));
// Each a hundred past the last, as the evening server is (clock.ts): with
// WORKER set every worker's main port is 9400 + N, so main + 1, + 2 and so on
// are other workers' main ports. Worker N's server here is 9600 + N and its
// proxy 9700 + N, a range no other worker uses.
const SERVER_OFFSET = 200;
const PROXY_OFFSET = 300;
const appPort = mainPort + SERVER_OFFSET;
const proxyPort = mainPort + PROXY_OFFSET;
export const proxyURL = `http://${host}:${proxyPort}`;

const state: { server?: ChildProcess; hasRestarted: boolean; said: string } = {
  hasRestarted: false,
  said: '',
};

function startServer() {
  state.said = '';
  state.server = spawn(binary ?? '', ['serve'], {
    stdio: ['ignore', 'pipe', 'pipe'],
    env: {
      ...process.env,
      DATABASE_URL: process.env['E2E_DATABASE_URL'] ?? '',
      LISTEN_ADDR: `${host}:${appPort}`,
      PUBLIC_URL: proxyURL,
      APP_ENV: 'test',
      CLOCK_FIXED: MORNING,
      DRAIN_DELAY: '0',
    },
  });
  const keep = (chunk: Buffer) => {
    state.said = (state.said + chunk.toString()).slice(-2000);
  };
  state.server.stdout?.on('data', keep);
  state.server.stderr?.on('data', keep);
}

async function stopServer() {
  const running = state.server;
  if (running?.exitCode !== null) return;
  const exited = new Promise((resolve) => running.once('exit', resolve));
  running.kill('SIGTERM');
  await exited;
}

async function serverIsUp() {
  for (let attempt = 0; attempt < 300; attempt++) {
    if (state.server?.exitCode !== null) break;
    try {
      const answer = await fetch(`http://${host}:${appPort}/api/v1/health`);
      if (answer.ok) return;
    } catch {
      // Not listening yet.
    }
    await new Promise((resolve) => setTimeout(resolve, 200));
  }
  throw new Error(`the server did not come up:\n${state.said}`);
}

/**
Forwards to the server; answers 502 when it is not there; after the restart,
says the version is the server's with "-next" on the stream and on health.
*/
const proxy = http.createServer((request, response) => {
  const upstream = http.request(
    {
      host,
      port: appPort,
      path: request.url,
      method: request.method,
      headers: request.headers,
    },
    (answer) => {
      const isVersioned =
        state.hasRestarted &&
        ['/api/v1/events', '/api/v1/health'].some((path) => request.url?.startsWith(path));
      // The page says its version too, and a screen reloads only onto a page
      // that is the version the server says.
      const isPage =
        state.hasRestarted && String(answer.headers['content-type']).startsWith('text/html');
      const headers = { ...answer.headers };
      if (isVersioned || isPage) delete headers['content-length'];
      response.writeHead(answer.statusCode ?? 502, headers);
      answer.on('data', (chunk: Buffer) => {
        const text = chunk.toString();
        const versioned = isVersioned ? text.replaceAll(/("version":"[^"]*)"/g, '$1-next"') : text;
        const out = isPage
          ? versioned.replace(/(<meta name="app-version" content="[^"]*)"/, '$1-next"')
          : versioned;
        response.write(isVersioned || isPage ? out : chunk);
      });
      answer.on('close', () => response.end());
    },
  );
  upstream.on('error', () => {
    if (!response.headersSent) response.writeHead(502, { 'content-type': 'text/plain' });
    response.end('Bad Gateway');
  });
  request.pipe(upstream);
});

/**
Refuses a port something already listens on. Its health would answer for a
server of ours that could not start there, and the spec would talk to
someone else's server.
*/
async function refuseTaken(port: number) {
  const isTaken = await new Promise<boolean>((resolve) => {
    const probe = net.connect({ host, port });
    probe.once('connect', () => {
      probe.destroy();
      resolve(true);
    });
    probe.once('error', () => {
      resolve(false);
    });
  });
  if (isTaken) throw new Error(`port ${String(port)} is taken: another server listens there`);
}

/**
Starts the server and the proxy, as the old version.
*/
export async function startBoth() {
  state.hasRestarted = false;
  await refuseTaken(appPort);
  if (!proxy.listening) await refuseTaken(proxyPort);
  startServer();
  await serverIsUp();
  if (!proxy.listening)
    await new Promise<void>((resolve) => proxy.listen(proxyPort, host, resolve));
}

/**
Stops the server and the proxy.
*/
export async function stopBoth() {
  await stopServer();
  if (proxy.listening) await new Promise((resolve) => proxy.close(resolve));
}

/**
Stops the server, waits long enough that a browser's own retry lands on the
proxy's 502, and starts it again as the new version.
*/
export async function restartAsNext() {
  await stopServer();
  await new Promise((resolve) => setTimeout(resolve, 6000));
  state.hasRestarted = true;
  await refuseTaken(appPort);
  startServer();
  await serverIsUp();
}
