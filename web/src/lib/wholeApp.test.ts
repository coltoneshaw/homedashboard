import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { health } from '@/test/wireFixtures';
import { appFilesOf, isWholeAppReady, SETTLE_FOR } from './wholeApp';

// The page Vite builds, as the server sends it.
const page = `<!doctype html><html><head>
<script src="/ground.js"></script>
<script type="module" crossorigin src="/assets/index-NEW.js"></script>
<link rel="stylesheet" crossorigin href="/assets/index-NEW.css">
</head><body><div id="root"></div><script src="/loadAgain.js"></script></body></html>`;

describe('appFilesOf', () => {
  it.each([
    { what: 'a built page', html: page, files: ['/assets/index-NEW.js', '/assets/index-NEW.css'] },
    {
      what: 'a module preload',
      html: '<link rel="modulepreload" href="/assets/vendor-A.js"><script type="module" src="/assets/index-B.js"></script>',
      files: ['/assets/index-B.js', '/assets/vendor-A.js'],
    },
    {
      what: 'the dev server, whose script is not a built file',
      html: '<script type="module" src="/src/app/main.tsx"></script>',
      files: [],
    },
    { what: 'nothing', html: '', files: [] },
  ])('reads the files of $what', ({ html, files }) => {
    expect(appFilesOf(html)).toEqual(files);
  });
});

interface Server {
  // Each health answer in turn: a version, or 'down'.
  healths: string[];
  page: string | number;
  script: { body: string; length?: number; status?: number; encoding?: string };
}

async function isReadyAfterSettling(): Promise<boolean> {
  const answer = isWholeAppReady('2');
  await vi.advanceTimersByTimeAsync(SETTLE_FOR);
  return answer;
}

describe('isWholeAppReady', () => {
  const asked: string[] = [];
  let server: Server;

  beforeEach(() => {
    vi.useFakeTimers();
    asked.length = 0;
    server = { healths: ['2', '2'], page, script: { body: 'export {};' } };
    vi.stubGlobal('fetch', (input: string) => {
      asked.push(input);
      if (input === '/api/v1/health') {
        const said = server.healths.shift() ?? 'down';
        return Promise.resolve(
          said === 'down'
            ? new Response('Bad Gateway', { status: 502 })
            : Response.json(health({ version: said })),
        );
      }
      if (input === '/') {
        return Promise.resolve(
          typeof server.page === 'number'
            ? new Response('', { status: server.page })
            : new Response(server.page, { status: 200 }),
        );
      }
      const { body, length, status = 200, encoding } = server.script;
      const headers: Record<string, string> = {
        'content-length': String(length ?? new TextEncoder().encode(body).length),
      };
      if (encoding) headers['content-encoding'] = encoding;
      return Promise.resolve(new Response(body, { status, headers }));
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it('says yes when the server is up on the version twice and every file came whole', async () => {
    expect(await isReadyAfterSettling()).toBe(true);
    expect(asked).toEqual([
      '/api/v1/health',
      '/',
      '/assets/index-NEW.js',
      '/assets/index-NEW.css',
      '/api/v1/health',
    ]);
  });

  it('asks the second time only after it has settled', async () => {
    const answer = isWholeAppReady('2');
    await vi.advanceTimersByTimeAsync(SETTLE_FOR - 1);
    expect(asked.filter((address) => address === '/api/v1/health')).toHaveLength(1);
    await vi.advanceTimersByTimeAsync(1);
    expect(await answer).toBe(true);
  });

  it.each([
    { what: 'the server runs another version', change: (s: Server) => (s.healths = ['3', '3']) },
    { what: 'the server is down', change: (s: Server) => (s.healths = ['down']) },
    {
      what: 'the server falls over after a first ok',
      change: (s: Server) => (s.healths = ['2', 'down']),
    },
    { what: 'the page does not load', change: (s: Server) => (s.page = 502) },
    { what: 'the page names no built files', change: (s: Server) => (s.page = '<p>proxy</p>') },
    {
      what: 'the script answers an error',
      change: (s: Server) => (s.script = { body: '', status: 502 }),
    },
    {
      what: 'the script ends short of its length',
      change: (s: Server) => (s.script = { body: 'export', length: 2_000_000 }),
    },
  ])('says no when $what', async ({ change }) => {
    change(server);
    expect(await isReadyAfterSettling()).toBe(false);
  });

  it('takes a compressed script at its word, since its length is not the body read', async () => {
    server.script = { body: 'export {};', length: 4, encoding: 'gzip' };
    expect(await isReadyAfterSettling()).toBe(true);
  });

  it('says no when the download fails on the way', async () => {
    vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')));
    expect(await isReadyAfterSettling()).toBe(false);
  });
});
