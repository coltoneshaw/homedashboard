import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { health } from '@/test/wireFixtures';
import {
  appFilesOf,
  ASK_WITHIN,
  checkWholeApp,
  entryScriptsOf,
  FILE_AT_MOST,
  FILE_STALLS_AFTER,
  type Readiness,
  SETTLE_FOR,
  versionOf,
} from './wholeApp';
import { WHOLE_MARK } from './wholeMark';

// The page Vite builds, as the server sends it.
const page = `<!doctype html><html><head>
<meta name="app-version" content="2">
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

describe('entryScriptsOf', () => {
  it.each([
    { what: 'a built page', html: page, files: ['/assets/index-NEW.js'] },
    {
      what: 'a module preload, which is a chunk and not an entry',
      html: '<link rel="modulepreload" href="/assets/vendor-A.js"><script type="module" src="/assets/index-B.js"></script>',
      files: ['/assets/index-B.js'],
    },
    {
      what: 'the dev server, whose script has no mark',
      html: '<script type="module" src="/src/app/main.tsx"></script>',
      files: [],
    },
  ])('reads the entry scripts of $what', ({ html, files }) => {
    expect(entryScriptsOf(html)).toEqual(files);
  });
});

describe('versionOf', () => {
  it.each([
    { what: 'a stamped page', html: page, version: '2' },
    { what: 'the dev server page', html: '<head><title>x</title></head>', version: undefined },
  ])('reads the version of $what', ({ html, version }) => {
    expect(versionOf(html)).toBe(version);
  });
});

interface Server {
  // Each health answer in turn: a version, or 'down'.
  healths: string[];
  page: string | number;
  script: { body: string; length?: number; status?: number; encoding?: string };
  styles?: number;
  // Each address in here never answers.
  stalls?: string[];
  // The script's body breaks while it is read.
  breaks?: boolean;
  // The script comes in these chunks, each this long after the last; a chunk
  // of null never comes, and the connection goes silent there.
  trickle?: { every: number; chunks: (string | null)[] };
}

async function readinessAfterSettling(): Promise<Readiness> {
  const answer = checkWholeApp('2');
  await vi.advanceTimersByTimeAsync(SETTLE_FOR);
  return answer;
}

describe('isWholeAppReady', () => {
  const asked: string[] = [];
  let server: Server;

  beforeEach(() => {
    vi.useFakeTimers();
    asked.length = 0;
    server = { healths: ['2', '2'], page, script: { body: `export {};${WHOLE_MARK}` } };
    vi.stubGlobal('fetch', (input: string, init?: RequestInit) => {
      asked.push(input);
      if (server.stalls?.includes(input)) {
        // Ends only when the caller gives up and aborts.
        return new Promise((_, reject) => {
          init?.signal?.addEventListener('abort', () => {
            reject(new DOMException('aborted', 'AbortError'));
          });
        });
      }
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
      if (input.endsWith('.css')) {
        return Promise.resolve(new Response('a{}', { status: server.styles ?? 200 }));
      }
      if (server.breaks) {
        const cut = new ReadableStream<Uint8Array>({
          start(control) {
            control.enqueue(new TextEncoder().encode('export'));
            control.error(new TypeError('network error'));
          },
        });
        return Promise.resolve(
          new Response(cut, { status: 200, headers: { 'content-encoding': 'gzip' } }),
        );
      }
      if (server.trickle) {
        const { every, chunks } = server.trickle;
        const timers: ReturnType<typeof setTimeout>[] = [];
        const slow = new ReadableStream<Uint8Array>({
          start(control) {
            init?.signal?.addEventListener('abort', () => {
              for (const timer of timers) clearTimeout(timer);
              control.error(new DOMException('aborted', 'AbortError'));
            });
            const next = (at: number) => {
              if (at === chunks.length) {
                control.close();
                return;
              }
              const chunk = chunks[at];
              if (chunk === null || chunk === undefined) return;
              timers.push(
                setTimeout(() => {
                  control.enqueue(new TextEncoder().encode(chunk));
                  next(at + 1);
                }, every),
              );
            };
            next(0);
          },
        });
        return Promise.resolve(
          new Response(slow, { status: 200, headers: { 'content-encoding': 'gzip' } }),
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
    expect(await readinessAfterSettling()).toBe('ready');
    expect(asked).toEqual([
      '/api/v1/health',
      '/',
      '/assets/index-NEW.js',
      '/assets/index-NEW.css',
      '/api/v1/health',
    ]);
  });

  it('asks the second time only after it has settled', async () => {
    const answer = checkWholeApp('2');
    await vi.advanceTimersByTimeAsync(SETTLE_FOR - 1);
    expect(asked.filter((address) => address === '/api/v1/health')).toHaveLength(1);
    await vi.advanceTimersByTimeAsync(1);
    expect(await answer).toBe('ready');
  });

  it.each([
    {
      why: 'server',
      what: 'the server runs another version',
      change: (s: Server) => (s.healths = ['3', '3']),
    },
    { why: 'server', what: 'the server is down', change: (s: Server) => (s.healths = ['down']) },
    {
      why: 'server',
      what: 'the server falls over after a first ok',
      change: (s: Server) => (s.healths = ['2', 'down']),
    },
    { why: 'server', what: 'the page does not load', change: (s: Server) => (s.page = 502) },
    {
      why: 'server',
      what: 'the page names no built files',
      change: (s: Server) => (s.page = '<p>proxy</p>'),
    },
    {
      why: 'broken',
      what: 'the script answers an error',
      change: (s: Server) => (s.script = { body: '', status: 502 }),
    },
    { why: 'broken', what: 'the stylesheet is missing', change: (s: Server) => (s.styles = 404) },
    {
      why: 'server',
      what: 'the page is an old copy of the server, stamped 1',
      change: (s: Server) => (s.page = page.replace('content="2"', 'content="1"')),
    },
    {
      why: 'server',
      what: 'the page is not stamped',
      change: (s: Server) => (s.page = page.replace(/<meta[^>]*>/, '')),
    },
    {
      why: 'broken',
      what: 'a compressed script breaks on the way',
      change: (s: Server) => (s.breaks = true),
    },
    {
      why: 'broken',
      what: 'the script ends short of its length',
      change: (s: Server) => (s.script = { body: 'export', length: 2_000_000 }),
    },
    {
      why: 'broken',
      what: 'the script is whole by its length but has no end mark',
      change: (s: Server) => (s.script = { body: 'export {};' }),
    },
    {
      why: 'broken',
      what: 'the script ends on the mark text but not its exact last bytes',
      change: (s: Server) => (s.script = { body: `export {};${WHOLE_MARK.trimEnd()}` }),
    },
    {
      why: 'broken',
      what: 'a compressed script is cut where it still parses',
      change: (s: Server) => (s.script = { body: 'export {};', length: 4, encoding: 'gzip' }),
    },
  ] as const)('says no ($why) when $what', async ({ change, why }) => {
    change(server);
    expect(await readinessAfterSettling()).toBe(why);
  });

  it('takes a compressed script at its word, since its length is not the body read', async () => {
    server.script = { body: `export {};${WHOLE_MARK}`, length: 4, encoding: 'gzip' };
    expect(await readinessAfterSettling()).toBe('ready');
  });

  it.each([
    { what: 'the health answer', address: '/api/v1/health', within: ASK_WITHIN },
    { what: 'the page', address: '/', within: ASK_WITHIN },
    { what: 'the script', address: '/assets/index-NEW.js', within: FILE_STALLS_AFTER },
  ])('gives up on $what when it stalls, and says why', async ({ address, within }) => {
    server.stalls = [address];
    let answer: Readiness | undefined;
    void checkWholeApp('2').then((found) => {
      answer = found;
    });
    await vi.advanceTimersByTimeAsync(within - 1);
    expect(answer).toBeUndefined();
    await vi.advanceTimersByTimeAsync(1);
    expect(answer).toBe('stalled');
  });

  // A slow wall on weak Wi-Fi: the script takes far longer than the silence
  // limit in all, but bytes keep arriving, so it keeps going.
  it.each([
    {
      what: 'slow but arriving completes',
      every: FILE_STALLS_AFTER - 1,
      chunks: ['export {};', ...Array.from({ length: 9 }, () => ''), WHOLE_MARK],
      after: 11 * (FILE_STALLS_AFTER - 1) + SETTLE_FOR,
      found: 'ready',
    },
    {
      what: 'stalled part way gives up',
      every: 1000,
      chunks: ['export {};', null],
      after: 1000 + FILE_STALLS_AFTER,
      found: 'stalled',
    },
    {
      what: 'a trickle that would never end stops at the cap',
      every: 1000,
      chunks: Array.from({ length: FILE_AT_MOST / 1000 + 10 }, () => 'x'),
      after: FILE_AT_MOST,
      found: 'stalled',
    },
  ])('a script that is $what', async ({ every, chunks, after, found }) => {
    server.trickle = { every, chunks };
    let answer: Readiness | undefined;
    void checkWholeApp('2').then((result) => {
      answer = result;
    });
    await vi.advanceTimersByTimeAsync(after - 1);
    expect(answer).toBeUndefined();
    await vi.advanceTimersByTimeAsync(1);
    expect(answer).toBe(found);
  });

  it('says unreachable when nothing answers at all', async () => {
    vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')));
    expect(await readinessAfterSettling()).toBe('unreachable');
  });
});
