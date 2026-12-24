import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fireEvent } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { stubApi } from '@/test/stubApi';
import { idlePhotos, session, todoList } from '@/test/wireFixtures';
import { activeWindowMs, neverActive, resetActivity, touchedBy } from './activity';
import { api } from './api';
import { setLeaving } from './leaving';

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
  resetActivity();
  setLeaving(false);
});

/**
A person's tap or key, as the browser would send it: `fireEvent` makes
events a script made, which never count.
*/
const byPerson = (type: string) => ({ type, isTrusted: true });

/**
The headers each request carried, by route.
*/
function listen() {
  const seen: (string | null)[] = [];
  const note = (headers: Headers) => {
    seen.push(headers.get('X-HD-Active'));
  };
  stubApi({
    'GET /todos': ({ headers }) => {
      note(headers);
      return todoList();
    },
    'GET /session': ({ headers }) => {
      note(headers);
      return session();
    },
    'GET /idle/photos': ({ headers }) => {
      note(headers);
      return idlePhotos();
    },
    'GET /themes': ({ headers }) => {
      note(headers);
      return { active: 'everyday', shown: '', themes: [] };
    },
  });
  return seen;
}

describe('X-HD-Active', () => {
  it.each([
    { name: 'a read just after a tap', touch: 'pointerdown', route: 'GET /todos', sent: true },
    { name: 'a read just after a key', touch: 'keydown', route: 'GET /todos', sent: true },
    {
      name: 'a read once the window is over',
      touch: 'pointerdown',
      after: activeWindowMs + 500,
      route: 'GET /todos',
      sent: false,
    },
    {
      name: 'a read once the window is over, the wall clock stepped back a minute',
      touch: 'pointerdown',
      clockBack: 60_000,
      after: activeWindowMs + 500,
      route: 'GET /todos',
      sent: false,
    },
    { name: 'a read with no tap at all', route: 'GET /todos', sent: false },
    { name: 'a read after focus', touch: 'focus', route: 'GET /todos', sent: false },
    {
      name: 'a read after the page comes into view',
      touch: 'visibilitychange',
      route: 'GET /todos',
      sent: false,
    },
    { name: 'a read after a wheel', touch: 'wheel', route: 'GET /todos', sent: false },
    {
      name: 'a read after a key a script made',
      synthetic: true,
      route: 'GET /todos',
      sent: false,
    },
    {
      name: 'the session poll, even just after a tap',
      touch: 'pointerdown',
      route: 'GET /session',
      sent: false,
    },
    {
      name: 'the idle photos, even just after a tap',
      touch: 'pointerdown',
      route: 'GET /idle/photos',
      sent: false,
    },
    {
      // One of the few reads a screen still makes then.
      name: 'a read while a sign-out is on its way',
      touch: 'pointerdown',
      leaving: true,
      route: 'GET /themes',
      sent: false,
    },
  ] as const)('$name: sent $sent', async (row) => {
    const seen = listen();
    // The listener starts with the first request, as on a page.
    await api('GET /session');
    seen.length = 0;
    if ('touch' in row) touchedBy(byPerson(row.touch));
    if ('synthetic' in row) fireEvent.keyDown(document.body, { key: 'a' });
    if ('leaving' in row) setLeaving(row.leaving);
    if ('clockBack' in row) vi.setSystemTime(Date.now() - row.clockBack);
    vi.advanceTimersByTime('after' in row ? row.after : 0);
    await api(row.route);
    expect(seen).toEqual([row.sent ? '1' : null]);
  });

  it('is asked again on a retry: a read retried after the window does not send it', async () => {
    const seen = listen();
    touchedBy(byPerson('pointerdown'));
    await api('GET /todos');
    vi.advanceTimersByTime(activeWindowMs + 500);
    await api('GET /todos');
    expect(seen).toEqual(['1', null]);
  });
});

/**
Source text with its block and line comments taken out.
*/
function withoutComments(text: string): string {
  return text.replaceAll(/\/\*[\s\S]*?\*\//g, '').replaceAll(/^\s*\/\/.*$/gm, '');
}

/**
Every source file under src, by path from src.
*/
function sources(directory: string, prefix = ''): { file: string; text: string }[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(directory, entry.name);
    if (entry.isDirectory()) return sources(full, `${prefix}${entry.name}/`);
    const isSource = /\.tsx?$/.test(entry.name) && !/\.test\.tsx?$/.test(entry.name);
    // Comments out: a word in a doc comment is not code.
    const text = isSource ? withoutComments(readFileSync(full, 'utf8')) : '';
    return isSource ? { file: `${prefix}${entry.name}`, text } : [];
  });
}

/**
The text of a call up to its own closing parenthesis.
*/
function upToClose(rest: string): string {
  let depth = 1;
  for (let index = 0; index < rest.length; index += 1) {
    const char = rest.charAt(index);
    if (char === '(') depth += 1;
    else if (char === ')') depth -= 1;
    if (depth === 0) return rest.slice(0, index);
  }
  return rest;
}

/**
The start of a call that takes query options: `useQuery`, `useQueries` or
`queryOptions`, with or without a type argument.
*/
const QUERY_CALL = /\b(?:useQuery|useQueries|queryOptions)(?:<[^(]*?>)?\(/;

/**
Routes listed for a reason other than a poll the scan can see.
*/
const listedAnyway: ReadonlySet<string> = new Set([
  // askServerVersion (lib/newVersion.ts) asks it whenever the page wakes.
  'GET /health',
]);

const everySource = sources(path.join(process.cwd(), 'src'));

/**
The routes a call asks: its own (by `api` or `call`), those of any options it
spreads from a helper in the same file (`...eventsQuery(from, to)`), and those
of a helper in the same file it calls (`askWithin(ms, signal)`).
*/
function routesOf(call: string, text: string): string[] {
  const asked = (part: string) =>
    Array.from(
      part.matchAll(/\b(?:api|apiBlob|call)\('([A-Z]+ [^']+)'/g),
      (found) => found[1] ?? '',
    );
  const spread = Array.from(call.matchAll(/\.\.\.(\w+)\(/g), (found) => found[1] ?? '');
  const helpers = Array.from(call.matchAll(/\b(\w+)\(/g), (found) => found[1] ?? '').filter(
    (name) => !spread.includes(name) && text.includes(`function ${name}(`),
  );
  return [
    ...asked(call),
    ...spread.flatMap((name) => {
      const start = text.indexOf(`function ${name}(`);
      if (start === -1) return [];
      const body = text.slice(start).split(QUERY_CALL)[1];
      return body === undefined ? [] : asked(upToClose(body));
    }),
    ...helpers.flatMap((name) => {
      // A helper's body runs to the first closing brace at the start of a line.
      const body = text.slice(text.indexOf(`function ${name}(`));
      const end = body.indexOf('\n}\n');
      return asked(end === -1 ? body : body.slice(0, end));
    }),
  ];
}

describe('a query a timer asks again', () => {
  // Each useQuery call with a refetchInterval, and the routes it asks.
  // Tests run from web/.
  const polls = everySource.flatMap(({ file, text }) =>
    text
      .split(QUERY_CALL)
      .slice(1)
      .map((call) => upToClose(call))
      .filter((call) => call.includes('refetchInterval'))
      .map((call) => ({ file, routes: routesOf(call, text) })),
  );

  it('is found', () => {
    expect(polls.map((poll) => poll.file)).toContain('shared/board/useSession.ts');
  });

  it.each(polls)('$file never counts as activity', ({ routes }) => {
    expect(routes.length).toBeGreaterThan(0);
    for (const route of routes) expect(neverActive).toContain(route);
  });

  it('is every refetchInterval in the code: none hides in a spread or a helper', () => {
    const written = everySource.reduce(
      (count, { text }) => count + (text.match(/\brefetchInterval\b/g) ?? []).length,
      0,
    );
    const read = everySource.reduce(
      (count, { text }) =>
        count +
        text
          .split(QUERY_CALL)
          .slice(1)
          .map((call) => upToClose(call))
          .reduce((inCall, call) => inCall + (call.match(/\brefetchInterval\b/g) ?? []).length, 0),
      0,
    );
    expect(read).toBe(written);
  });

  it('is all the list holds', () => {
    const polled = new Set(polls.flatMap((poll) => poll.routes));
    expect(
      [...neverActive].filter((route) => !polled.has(route) && !listedAnyway.has(route)),
    ).toEqual([]);
  });
});
