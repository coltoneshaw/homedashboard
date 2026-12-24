import { api } from './api';

/**
How long apart the two health answers are, so a server in its first seconds
has settled before a screen reloads onto it.
*/
export const SETTLE_FOR = 5000;

/**
The app's own files the page at `/` loads: its module script and its
stylesheets, by address. Read from the page the server sends, so they are the
new version's files and not this page's.
*/
export function appFilesOf(page: string): string[] {
  const files: string[] = [];
  const scripts = page.match(/<script\b[^>]*>/g) ?? [];
  const links = page.match(/<link\b[^>]*>/g) ?? [];
  for (const tag of scripts) {
    if (!/\btype="module"/.test(tag)) continue;
    const source = /\bsrc="([^"]+)"/.exec(tag)?.[1];
    if (source !== undefined) files.push(source);
  }
  for (const tag of links) {
    if (!/\brel="(stylesheet|modulepreload)"/.test(tag)) continue;
    const address = /\bhref="([^"]+)"/.exec(tag)?.[1];
    if (address !== undefined) files.push(address);
  }
  return files.filter((file) => file.startsWith('/assets/'));
}

async function isUpAt(version: string): Promise<boolean> {
  try {
    const health = await api('GET /health');
    return health.status === 'ok' && health.version === version;
  } catch {
    return false;
  }
}

// The app's own static files, not the API: `api()` is for /api/v1 only.
async function isWhole(address: string, init: RequestInit): Promise<boolean> {
  const response = await fetch(address, init);
  if (!response.ok) return false;
  const body = await response.arrayBuffer();
  // A body cut short rejects. One that ends early is caught by its length,
  // which only counts the body as read when nothing compressed it on the way.
  const length = response.headers.get('content-length');
  const isPlain = (response.headers.get('content-encoding') ?? 'identity') === 'identity';
  return length === null || !isPlain || Number(length) === body.byteLength;
}

/**
Whether a screen may reload onto `version` now: the server has said it runs
that version and is healthy twice, `SETTLE_FOR` apart, and the new page's
script and styles have each come down whole once. They are kept for a year
by the browser (immutable assets), so the reload reads them from its cache,
instead of over a network that has just been through a server restart. Any
failure is a no, to be asked again later.
*/
export async function isWholeAppReady(version: string): Promise<boolean> {
  try {
    if (!(await isUpAt(version))) return false;
    const page = await fetch('/', { cache: 'no-store' });
    if (!page.ok) return false;
    const files = appFilesOf(await page.text());
    if (files.length === 0) return false;
    for (const file of files) {
      // From the browser's cache when an earlier try already brought it
      // whole (the files are immutable), so a try again costs little.
      if (!(await isWhole(file, { cache: 'default' }))) return false;
    }
    await new Promise((resolve) => setTimeout(resolve, SETTLE_FOR));
    return await isUpAt(version);
  } catch {
    return false;
  }
}
