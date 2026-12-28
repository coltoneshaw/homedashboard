import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, act } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { stubApi } from '@/test/renderUi';
import { health } from '@/test/wireFixtures';
import {
  askServerVersion,
  noteServerVersion,
  resetNewVersion,
  useIsUpdateOverdue,
  useReloadOnNewVersion,
  ASKED_RETRY_WAITS,
  updateNow,
  useUpdateFailure,
  useUpdateStatus,
  useVersions,
} from './newVersion';
import { checkWholeApp, type Readiness } from './wholeApp';

// Whether the new version's files have come down whole is its own module's
// test (wholeApp.test.ts); here it answers as each test says.
vi.mock('./wholeApp', () => ({ checkWholeApp: vi.fn() }));
const checked = vi.mocked(checkWholeApp);

const reload = vi.fn();
const queries = { client: new QueryClient() };
const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={queries.client}>{children}</QueryClientProvider>
);

beforeEach(() => {
  queries.client = new QueryClient();
  vi.useFakeTimers();
  vi.stubGlobal('location', { reload });
  sessionStorage.clear();
  resetNewVersion();
  reload.mockClear();
  checked.mockReset();
  checked.mockResolvedValue('ready');
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  document.body.replaceChildren();
  document.head.querySelector('meta[name="app-version"]')?.remove();
  setHidden(false);
});

function setHidden(isHidden: boolean) {
  Object.defineProperty(document, 'visibilityState', {
    configurable: true,
    get: () => (isHidden ? 'hidden' : 'visible'),
  });
}

async function open(versions: string[], before?: () => void) {
  renderHook(
    () => {
      useReloadOnNewVersion();
    },
    { wrapper },
  );
  noteServerVersion('1');
  before?.();
  act(() => {
    for (const v of versions) noteServerVersion(v);
  });
  await settle();
}

// Lets the readiness answer (a promise) arrive; it changes nothing on screen.
async function settle() {
  for (let turn = 0; turn < 5; turn++) await Promise.resolve();
}

const wait = (ms: number) => {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
};

describe('reload on a new version', () => {
  it.each([
    { name: 'same version does not reload', versions: ['1'], calls: 1 - 1 },
    { name: 'a new version on an idle screen reloads once', versions: ['2'], calls: 1 },
    { name: 'the new version said again still reloads once', versions: ['2', '2'], calls: 1 },
  ])('$name', async ({ versions, calls }) => {
    await open(versions);
    wait(60_000);
    wait(60_000);
    expect(reload).toHaveBeenCalledTimes(calls);
  });

  it('waits while a dialog is open, then reloads', async () => {
    const dialog = document.createElement('div');
    dialog.setAttribute('role', 'dialog');
    await open(['2'], () => {
      document.body.append(dialog);
    });
    wait(90_000);
    expect(reload).not.toHaveBeenCalled();
    dialog.remove();
    wait(6000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits while a text field has focus', async () => {
    const input = document.createElement('input');
    await open(['2'], () => {
      document.body.append(input);
      input.focus();
    });
    wait(90_000);
    expect(reload).not.toHaveBeenCalled();
    input.blur();
    wait(6000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits while typing and while arranging', async () => {
    const handle = document.createElement('div');
    handle.dataset['ownDrag'] = '';
    await open(['2'], () => {
      document.body.append(handle);
    });
    wait(60_000);
    expect(reload).not.toHaveBeenCalled();
    handle.remove();
    document.dispatchEvent(new Event('keydown'));
    wait(20_000);
    expect(reload).not.toHaveBeenCalled();
    wait(20_000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('does not loop when the versions still differ after a reload', async () => {
    sessionStorage.setItem('homedashboard.reloadedFor', '2');
    await open(['2']);
    wait(120_000);
    expect(reload).not.toHaveBeenCalled();
  });
});

describe('reload on a new version, wherever the reader is', () => {
  it('reloads at once when the reader moves to another page', async () => {
    const view = renderHook(
      ({ path }) => {
        useReloadOnNewVersion(path);
      },
      { initialProps: { path: '/today' }, wrapper },
    );
    noteServerVersion('1');
    act(() => {
      noteServerVersion('2');
      document.dispatchEvent(new Event('pointerdown'));
    });
    await settle();
    view.rerender({ path: '/admin' });
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it.each([
    {
      name: 'a write is in flight',
      busy: () => {
        const writes = vi.spyOn(queries.client, 'isMutating').mockReturnValue(1);
        return () => writes.mockReturnValue(0);
      },
    },
    {
      name: 'the PIN pad is open',
      busy: () => {
        const pad = document.createElement('div');
        pad.setAttribute('role', 'dialog');
        document.body.append(pad);
        return () => {
          pad.remove();
        };
      },
    },
  ])('waits on moving while $name, then reloads when it is over', async ({ busy }) => {
    const view = renderHook(
      ({ path }) => {
        useReloadOnNewVersion(path);
      },
      { initialProps: { path: '/today' }, wrapper },
    );
    noteServerVersion('1');
    act(() => {
      noteServerVersion('2');
    });
    await settle();
    const done = busy();
    view.rerender({ path: '/admin' });
    expect(reload).not.toHaveBeenCalled();
    wait(60_000);
    expect(reload).not.toHaveBeenCalled();
    done();
    wait(6000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('does not reload on moving when nothing is waiting', () => {
    const view = renderHook(
      ({ path }) => {
        useReloadOnNewVersion(path);
      },
      { initialProps: { path: '/today' }, wrapper },
    );
    noteServerVersion('1');
    view.rerender({ path: '/admin' });
    expect(reload).not.toHaveBeenCalled();
  });

  it('reloads a page nobody can see without waiting out the quiet rule', async () => {
    await open(['2'], () => {
      document.dispatchEvent(new Event('keydown'));
    });
    act(() => {
      setHidden(true);
      document.dispatchEvent(new Event('visibilitychange'));
    });
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('offers Update after a minute of waiting', async () => {
    const input = document.createElement('input');
    const overdue = renderHook(() => useIsUpdateOverdue());
    await open(['2'], () => {
      document.body.append(input);
      input.focus();
    });
    wait(55_000);
    expect(overdue.result.current).toBe(false);
    wait(15_000);
    expect(overdue.result.current).toBe(true);
    expect(reload).not.toHaveBeenCalled();
  });

  it('knows its own version from the page, so the first word from a new server counts', async () => {
    const meta = document.createElement('meta');
    meta.name = 'app-version';
    meta.content = 'old';
    document.head.append(meta);
    resetNewVersion();
    const versions = renderHook(() => useVersions());
    renderHook(
      () => {
        useReloadOnNewVersion();
      },
      { wrapper },
    );
    act(() => {
      noteServerVersion('new');
    });
    await settle();
    expect(versions.result.current).toEqual({ page: 'old', server: 'new' });
    wait(60_000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('asks the server when told to, at most once in ten seconds', async () => {
    let asked = 0;
    stubApi({
      'GET /health': () => {
        asked++;
        return health({ version: '2' });
      },
    });
    const versions = renderHook(() => useVersions());
    noteServerVersion('1');
    await act(async () => {
      await askServerVersion();
      await askServerVersion();
    });
    expect(asked).toBe(1);
    expect(versions.result.current).toEqual({ page: '1', server: '2' });
  });
});

describe('reload only onto a version whose files came whole', () => {
  it('stays on this page while the new version is never ready, trying less and less often', async () => {
    const tries: number[] = [];
    checked.mockImplementation(() => {
      tries.push(elapsed);
      return Promise.resolve('stalled' as const);
    });
    let elapsed = 0;
    await open(['2']);
    // Checked every 5 seconds for 20 minutes.
    while (elapsed < 20 * 60_000) {
      elapsed += 5000;
      wait(5000);
      await settle();
    }
    expect(reload).not.toHaveBeenCalled();
    // 15 s, then a minute, then five minutes each time.
    expect(tries).toEqual([0, 15_000, 75_000, 375_000, 675_000, 975_000]);
    checked.mockResolvedValue('ready');
    for (let step = 0; step < 60; step++) {
      wait(5000);
      await settle();
    }
    expect(reload).toHaveBeenCalledOnce();
  });

  it('does not reload on moving to another page before the version is ready', async () => {
    checked.mockResolvedValue('stalled');
    const view = renderHook(
      ({ path }) => {
        useReloadOnNewVersion(path);
      },
      { initialProps: { path: '/today' }, wrapper },
    );
    noteServerVersion('1');
    act(() => {
      noteServerVersion('2');
    });
    await settle();
    view.rerender({ path: '/admin' });
    expect(reload).not.toHaveBeenCalled();
  });

  it('Update tapped before the version is ready reloads the moment it is', async () => {
    let answer: ((found: Readiness) => void) | undefined;
    // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
    const held = new Promise<Readiness>((resolve) => {
      answer = resolve;
    });
    checked.mockReturnValue(held);
    await open(['2'], () => {
      document.dispatchEvent(new Event('keydown'));
    });
    const status = renderHook(() => useUpdateStatus());
    expect(status.result.current).toBe('idle');
    act(() => {
      updateNow();
    });
    expect(status.result.current).toBe('getting');
    expect(reload).not.toHaveBeenCalled();
    answer?.('ready');
    await settle();
    expect(reload).toHaveBeenCalledOnce();
  });

  it('Update tapped while tries are spaced out tries again at once', async () => {
    checked.mockResolvedValue('stalled');
    await open(['2']);
    wait(5000);
    await settle();
    expect(checked).toHaveBeenCalledTimes(1);
    checked.mockResolvedValue('ready');
    act(() => {
      updateNow();
    });
    await settle();
    expect(checked).toHaveBeenCalledTimes(2);
    expect(reload).toHaveBeenCalledOnce();
  });

  it.each([
    { what: 'stalled', words: 'The connection stopped sending.' },
    { what: 'unreachable', words: 'The server could not be reached.' },
  ] as const)(
    'Update tries again on its own, then says it failed and why ($what), and tries again on a tap',
    async ({ what, words }) => {
      checked.mockResolvedValue(what);
      await open(['2']);
      wait(5000);
      await settle();
      const status = renderHook(() => ({ at: useUpdateStatus(), why: useUpdateFailure() }));
      act(() => {
        updateNow();
      });
      expect(status.result.current.at).toBe('getting');
      const before = checked.mock.calls.length;
      for (const gap of ASKED_RETRY_WAITS) {
        await act(async () => {
          await settle();
        });
        expect(status.result.current).toEqual({ at: 'getting', why: undefined });
        await act(async () => {
          await vi.advanceTimersByTimeAsync(gap);
        });
      }
      await act(async () => {
        await settle();
      });
      expect(checked.mock.calls.length - before).toBeGreaterThanOrEqual(ASKED_RETRY_WAITS.length);
      expect(status.result.current).toEqual({ at: 'failed', why: words });
      checked.mockResolvedValue('ready');
      act(() => {
        updateNow();
      });
      expect(status.result.current).toEqual({ at: 'getting', why: undefined });
      await settle();
      expect(reload).toHaveBeenCalledOnce();
    },
  );

  it('Update cut off once is tried again on its own and completes', async () => {
    checked.mockResolvedValue('broken');
    await open(['2']);
    wait(5000);
    await settle();
    const status = renderHook(() => useUpdateStatus());
    act(() => {
      updateNow();
    });
    await act(async () => {
      await settle();
    });
    checked.mockResolvedValue('ready');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(ASKED_RETRY_WAITS[0] ?? 0);
    });
    await settle();
    expect(status.result.current).toBe('getting');
    expect(reload).toHaveBeenCalledOnce();
  });

  it.each([
    {
      name: 'a dialog opens',
      busy: () => {
        const pad = document.createElement('div');
        pad.setAttribute('role', 'dialog');
        document.body.append(pad);
        return () => {
          pad.remove();
        };
      },
    },
    {
      name: 'a write starts',
      busy: () => {
        const writes = vi.spyOn(queries.client, 'isMutating').mockReturnValue(1);
        return () => writes.mockReturnValue(0);
      },
    },
  ])(
    'Update tapped, then $name before it is ready: no reload until that is over',
    async ({ busy }) => {
      let answer: ((found: Readiness) => void) | undefined;
      // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
      const held = new Promise<Readiness>((resolve) => {
        answer = resolve;
      });
      checked.mockReturnValue(held);
      await open(['2']);
      const status = renderHook(() => useUpdateStatus());
      act(() => {
        updateNow();
      });
      const done = busy();
      answer?.('ready');
      await settle();
      wait(60_000);
      expect(reload).not.toHaveBeenCalled();
      expect(status.result.current).toBe('getting');
      done();
      // The tap asked for it: no wait for a quiet half minute, only the next check.
      document.dispatchEvent(new Event('keydown'));
      wait(5000);
      expect(reload).toHaveBeenCalledOnce();
    },
  );
});
