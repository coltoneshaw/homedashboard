import { api } from './api';
import { WHOLE_MARK } from './wholeMark';

/**
How long apart the two health answers are, so a server in its first seconds
has settled before a screen reloads onto it.
*/
export const SETTLE_FOR = 5000;

/**
The longest a health answer or the page may take, and the longest one of the
app's files may take to come down. A connection that stalls after a restart
is the very fault this guards against: it ends, and counts as not ready.
*/
export const ASK_WITHIN = 10_000;
export const FILE_WITHIN = 30_000;

/**
Runs `ask` with a signal that aborts after `ms`, and gives up on it then
even if it ignores the signal. A plain timer, not AbortSignal.timeout, so
every browser the wall supports gets the same limit.
*/
async function within<T>(ms: number, ask: (signal: AbortSignal) => Promise<T>): Promise<T> {
  const control = new AbortController();
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<never>((_, reject) => {
    timer = setTimeout(() => {
      control.abort();
      reject(new Error('wholeApp: no answer in time'));
    }, ms);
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

async function isUpAt(version: string): Promise<boolean> {
  try {
    const health = await within(ASK_WITHIN, () => api('GET /health'));
    return health.status === 'ok' && health.version === version;
  } catch {
    return false;
  }
}

// The app's own static files, not the API: `api()` is for /api/v1 only.
async function isWhole(address: string, isEntry: boolean): Promise<boolean> {
  const { response, body } = await within(FILE_WITHIN, async (signal) => {
    // The browser's cache answers when an earlier try already brought it
    // whole (the files are immutable), so a try again costs little.
    const answer = await fetch(address, { signal });
    return { response: answer, body: answer.ok ? await answer.arrayBuffer() : undefined };
  });
  if (body === undefined || !response.ok) return false;
  // An entry script ends with the build's mark, whatever compressed it.
  if (isEntry && !isMarkedAtEnd(body)) return false;
  // A body cut short rejects. One that ends early is caught by its length,
  // which only counts the body as read when nothing compressed it on the way.
  const length = response.headers.get('content-length');
  const isPlain = (response.headers.get('content-encoding') ?? 'identity') === 'identity';
  return length === null || !isPlain || Number(length) === body.byteLength;
}

function isMarkedAtEnd(body: ArrayBuffer): boolean {
  // The exact last bytes, newlines too: the mark's text is also in the bundle
  // as a string, so a body cut just after that one must not pass.
  const end = new TextDecoder().decode(body.slice(-2 * WHOLE_MARK.length));
  return end.endsWith(WHOLE_MARK);
}

/**
Whether a screen may reload onto `version` now: the server has said it runs
that version and is healthy twice, `SETTLE_FOR` apart, the page it sends is
stamped with that version, and the new page's script (to its end mark) and styles have each
come down whole once, every ask within its limit. They are kept for a year
by the browser (immutable assets), so the reload reads them from its cache,
instead of over a network that has just been through a server restart. Any
failure is a no, to be asked again later.
*/
export async function isWholeAppReady(version: string): Promise<boolean> {
  try {
    if (!(await isUpAt(version))) return false;
    const page = await within(ASK_WITHIN, async (signal) => {
      const answer = await fetch('/', { cache: 'no-store', signal });
      return answer.ok ? answer.text() : undefined;
    });
    // The page must be the new version's: behind a proxy an old copy of the
    // server can still answer for /, and its files are already in the cache.
    if (page === undefined || versionOf(page) !== version) return false;
    const files = appFilesOf(page);
    const entries = new Set(entryScriptsOf(page));
    if (entries.size === 0) return false;
    for (const file of files) {
      if (!(await isWhole(file, entries.has(file)))) return false;
    }
    await new Promise((resolve) => setTimeout(resolve, SETTLE_FOR));
    return await isUpAt(version);
  } catch {
    return false;
  }
}
