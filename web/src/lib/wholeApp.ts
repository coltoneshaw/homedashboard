import { api } from './api';
import { WHOLE_MARK } from './wholeMark';

/**
How long apart the two health answers are, so a server in its first seconds
has settled before a screen reloads onto it.
*/
export const SETTLE_FOR = 5000;

/**
The longest a health answer or the page may take. A connection that stalls
after a restart is the very fault this guards against: it ends, and counts as
not ready.
*/
export const ASK_WITHIN = 10_000;

/**
The longest one of the app's files may go without a byte arriving, and the
longest it may take in all. A slow wall on weak Wi-Fi can take minutes over
the main script and still bring it whole, so the limit is on silence, not on
the whole file; the cap only ends a trickle that would never finish.
*/
export const FILE_STALLS_AFTER = 30_000;
export const FILE_AT_MOST = 600_000;

/**
Why the new version is not ready: the server is not up on it yet, the
connection stopped sending, a file came down broken or short, or the server
could not be reached at all.
*/
export type WhyNot = 'server' | 'stalled' | 'broken' | 'unreachable';

/**
What `checkWholeApp` found: ready, or why not.
*/
export type Readiness = 'ready' | WhyNot;

class Stalled extends Error {
  constructor() {
    super('wholeApp: no answer in time');
  }
}

class Unreachable extends Error {
  constructor(cause: unknown) {
    super('wholeApp: could not reach the server', { cause });
  }
}

function why(error: unknown): WhyNot {
  if (error instanceof Stalled) return 'stalled';
  if (error instanceof Unreachable) return 'unreachable';
  return 'broken';
}

// A fetch that rejects before any answer: the network, not the file.
async function reach(address: string, init: RequestInit): Promise<Response> {
  try {
    return await fetch(address, init);
  } catch (error) {
    if (init.signal?.aborted === true) throw error;
    throw new Unreachable(error);
  }
}

/**
Runs `ask` with a signal that aborts after `ASK_WITHIN`, and gives up on it then
even if it ignores the signal. A plain timer, not AbortSignal.timeout, so
every browser the wall supports gets the same limit.
*/
async function within<T>(ask: (signal: AbortSignal) => Promise<T>): Promise<T> {
  const control = new AbortController();
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<never>((_, reject) => {
    timer = setTimeout(() => {
      control.abort();
      reject(new Stalled());
    }, ASK_WITHIN);
  });
  try {
    return await Promise.race([ask(control.signal), late]);
  } finally {
    clearTimeout(timer);
  }
}

/**
The version the server wrote into a page it sent, or nothing.
*/
export function versionOf(page: string): string | undefined {
  const metas = page.match(/<meta\b[^>]*>/g) ?? [];
  for (const tag of metas) {
    if (!/\bname="app-version"/.test(tag)) continue;
    return /\bcontent="([^"]*)"/.exec(tag)?.[1];
  }
  return undefined;
}

/**
The app's entry scripts the page at `/` loads, by address: its module scripts
under /assets/. The build ends each with `WHOLE_MARK`.
*/
export function entryScriptsOf(page: string): string[] {
  const files: string[] = [];
  const scripts = page.match(/<script\b[^>]*>/g) ?? [];
  for (const tag of scripts) {
    if (!/\btype="module"/.test(tag)) continue;
    const source = /\bsrc="([^"]+)"/.exec(tag)?.[1];
    if (source?.startsWith('/assets/')) files.push(source);
  }
  return files;
}

/**
The app's own files the page at `/` loads: its module script and its
stylesheets, by address. Read from the page the server sends, so they are the
new version's files and not this page's.
*/
export function appFilesOf(page: string): string[] {
  const files = entryScriptsOf(page);
  const links = page.match(/<link\b[^>]*>/g) ?? [];
  for (const tag of links) {
    if (!/\brel="(stylesheet|modulepreload)"/.test(tag)) continue;
    const address = /\bhref="([^"]+)"/.exec(tag)?.[1];
    if (address?.startsWith('/assets/')) files.push(address);
  }
  return files;
}

async function upAt(version: string): Promise<Readiness> {
  try {
    const health = await within(() => api('GET /health'));
    return health.status === 'ok' && health.version === version ? 'ready' : 'server';
  } catch (error) {
    if (error instanceof Stalled) return 'stalled';
    // The API client turns a refused connection into a TypeError.
    return error instanceof TypeError ? 'unreachable' : 'server';
  }
}

interface Fetched {
  response: Response;
  body: ArrayBuffer | undefined;
}

/**
Fetches one of the app's files whole, giving up once no byte has arrived for
`FILE_STALLS_AFTER`, or after `FILE_AT_MOST` in all.
*/
async function fetchFile(address: string): Promise<Fetched> {
  const control = new AbortController();
  let reject: ((error: Error) => void) | undefined;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers, nor do the wall's older browsers
  const gaveUp = new Promise<never>((_, rejectWith) => {
    reject = rejectWith;
  });
  const stop = (error: Error) => {
    control.abort();
    reject?.(error);
  };
  let silence: ReturnType<typeof setTimeout> | undefined;
  const heard = () => {
    clearTimeout(silence);
    silence = setTimeout(() => {
      stop(new Stalled());
    }, FILE_STALLS_AFTER);
  };
  const cap = setTimeout(() => {
    stop(new Stalled());
  }, FILE_AT_MOST);
  const read = async (): Promise<Fetched> => {
    // The browser's cache answers when an earlier try already brought it
    // whole (the files are immutable), so a try again costs little.
    const response = await reach(address, { signal: control.signal });
    heard();
    if (!response.ok) return { response, body: undefined };
    if (response.body === null) return { response, body: await response.arrayBuffer() };
    const reader = response.body.getReader();
    const parts: Uint8Array[] = [];
    let size = 0;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      parts.push(value);
      size += value.byteLength;
      heard();
    }
    const body = new Uint8Array(size);
    let at = 0;
    for (const part of parts) {
      body.set(part, at);
      at += part.byteLength;
    }
    return { response, body: body.buffer };
  };
  heard();
  try {
    return await Promise.race([read(), gaveUp]);
  } finally {
    clearTimeout(silence);
    clearTimeout(cap);
  }
}

// The app's own static files, not the API: `api()` is for /api/v1 only.
async function fileIsWhole(address: string, isEntry: boolean): Promise<Readiness> {
  const { response, body } = await fetchFile(address);
  if (body === undefined || !response.ok) return 'broken';
  // An entry script ends with the build's mark, whatever compressed it.
  if (isEntry && !isMarkedAtEnd(body)) return 'broken';
  // A body cut short rejects. One that ends early is caught by its length,
  // which only counts the body as read when nothing compressed it on the way.
  const length = response.headers.get('content-length');
  const isPlain = (response.headers.get('content-encoding') ?? 'identity') === 'identity';
  return length === null || !isPlain || Number(length) === body.byteLength ? 'ready' : 'broken';
}

function isMarkedAtEnd(body: ArrayBuffer): boolean {
  // The exact last bytes, newlines too: the mark's text is also in the bundle
  // as a string, so a body cut just after that one must not pass.
  const end = new TextDecoder().decode(body.slice(-2 * WHOLE_MARK.length));
  return end.endsWith(WHOLE_MARK);
}

/**
Whether a screen may reload onto `version` now, and if not, why: the server
has said it runs that version and is healthy twice, `SETTLE_FOR` apart, the
page it sends is stamped with that version, and the new page's script (to its
end mark) and styles have each come down whole once, each within its limits.
They are kept for a year by the browser (immutable assets), so the reload
reads them from its cache, instead of over a network that has just been
through a server restart. Any failure is a no, to be asked again later.
*/
export async function checkWholeApp(version: string): Promise<Readiness> {
  try {
    const first = await upAt(version);
    if (first !== 'ready') return first;
    const page = await within(async (signal) => {
      const answer = await reach('/', { cache: 'no-store', signal });
      return answer.ok ? answer.text() : undefined;
    });
    // The page must be the new version's: behind a proxy an old copy of the
    // server can still answer for /, and its files are already in the cache.
    if (page === undefined || versionOf(page) !== version) return 'server';
    const files = appFilesOf(page);
    const entries = new Set(entryScriptsOf(page));
    if (entries.size === 0) return 'server';
    for (const file of files) {
      const found = await fileIsWhole(file, entries.has(file));
      if (found !== 'ready') return found;
    }
    await new Promise((resolve) => setTimeout(resolve, SETTLE_FOR));
    return await upAt(version);
  } catch (error) {
    return why(error);
  }
}
