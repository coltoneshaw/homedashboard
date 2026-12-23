import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fireEvent } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { stubApi } from '@/test/stubApi';
import { idlePhotos, session, todoList } from '@/test/wireFixtures';
import { activeWindowMs, neverActive, resetActivity } from './activity';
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

describe('X-HD-Active', () => {
  it.each([
    { name: 'a read just after a tap', input: 'tap', after: 0, route: 'GET /todos', sent: true },
    { name: 'a read just after a key', input: 'key', after: 0, route: 'GET /todos', sent: true },
    {
      name: 'a read once the window is over',
      input: 'tap',
      after: activeWindowMs + 500,
      route: 'GET /todos',
      sent: false,
    },
    {
      name: 'a read with no tap at all',
      input: 'none',
      after: 0,
      route: 'GET /todos',
      sent: false,
    },
    {
      name: 'the session poll, even just after a tap',
      input: 'tap',
      after: 0,
      route: 'GET /session',
      sent: false,
    },
    {
      name: 'the idle photos, even just after a tap',
      input: 'tap',
      after: 0,
      route: 'GET /idle/photos',
      sent: false,
    },
    {
      name: 'a read while a sign-out is on its way',
      input: 'tap',
      after: 0,
      route: 'GET /session',
      leaving: true,
      sent: false,
    },
  ] as const)('$name: sent $sent', async ({ input, after, route, sent, ...rest }) => {
    const seen: (string | null)[] = [];
    stubApi({
      'GET /todos': ({ headers }) => {
        seen.push(headers.get('X-HD-Active'));
        return todoList();
      },
      'GET /session': ({ headers }) => {
        seen.push(headers.get('X-HD-Active'));
        return session();
      },
      'GET /idle/photos': ({ headers }) => {
        seen.push(headers.get('X-HD-Active'));
        return idlePhotos();
      },
    });
    // The listener starts with the first request, as on a page.
    await api('GET /session');
    seen.length = 0;
    const press = {
      tap: () => fireEvent.pointerDown(document.body),
      key: () => fireEvent.keyDown(document.body, { key: 'a' }),
      none: () => true,
    };
    press[input]();
    if ('leaving' in rest) setLeaving(rest.leaving);
    vi.advanceTimersByTime(after);
    await api(route);
    expect(seen).toEqual([sent ? '1' : null]);
  });
});

/**
Every source file under src, by path from src.
*/
function sources(directory: string, prefix = ''): { file: string; text: string }[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(directory, entry.name);
    if (entry.isDirectory()) return sources(full, `${prefix}${entry.name}/`);
    const isSource = /\.tsx?$/.test(entry.name) && !/\.test\.tsx?$/.test(entry.name);
    return isSource ? { file: `${prefix}${entry.name}`, text: readFileSync(full, 'utf8') } : [];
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

describe('a query a timer asks again', () => {
  // Each useQuery call with a refetchInterval, and the routes it asks.
  // Tests run from web/.
  const polls = sources(path.join(process.cwd(), 'src')).flatMap(({ file, text }) =>
    text
      .split(/useQuery(?:<[^(]*?>)?\(/)
      .slice(1)
      .map((call) => upToClose(call))
      .filter((call) => call.includes('refetchInterval'))
      .map((call) => ({
        file,
        routes: Array.from(call.matchAll(/api\('([A-Z]+ [^']+)'/g), (found) => found[1] ?? ''),
      })),
  );

  it('is found', () => {
    expect(polls.map((poll) => poll.file)).toContain('shared/board/useSession.ts');
  });

  it.each(polls)('$file never counts as activity', ({ routes }) => {
    expect(routes.length).toBeGreaterThan(0);
    for (const route of routes) expect(neverActive).toContain(route);
  });

  it('is all the list holds', () => {
    const polled = new Set(polls.flatMap((poll) => poll.routes));
    expect([...neverActive].filter((route) => !polled.has(route))).toEqual([]);
  });
});
