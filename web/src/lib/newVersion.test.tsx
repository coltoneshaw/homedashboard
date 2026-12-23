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
  useVersions,
} from './newVersion';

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

function open(versions: string[], before?: () => void) {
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
  ])('$name', ({ versions, calls }) => {
    open(versions);
    wait(60_000);
    wait(60_000);
    expect(reload).toHaveBeenCalledTimes(calls);
  });

  it('waits while a dialog is open, then reloads', () => {
    const dialog = document.createElement('div');
    dialog.setAttribute('role', 'dialog');
    open(['2'], () => {
      document.body.append(dialog);
    });
    wait(90_000);
    expect(reload).not.toHaveBeenCalled();
    dialog.remove();
    wait(6000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits while a text field has focus', () => {
    const input = document.createElement('input');
    open(['2'], () => {
      document.body.append(input);
      input.focus();
    });
    wait(90_000);
    expect(reload).not.toHaveBeenCalled();
    input.blur();
    wait(6000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits while typing and while arranging', () => {
    const handle = document.createElement('div');
    handle.dataset['ownDrag'] = '';
    open(['2'], () => {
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

  it('does not loop when the versions still differ after a reload', () => {
    sessionStorage.setItem('homedashboard.reloadedFor', '2');
    open(['2']);
    wait(120_000);
    expect(reload).not.toHaveBeenCalled();
  });
});

describe('reload on a new version, wherever the reader is', () => {
  it('reloads at once when the reader moves to another page', () => {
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
  ])('waits on moving while $name, then reloads when it is over', ({ busy }) => {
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

  it('reloads a page nobody can see without waiting out the quiet rule', () => {
    open(['2'], () => {
      document.dispatchEvent(new Event('keydown'));
    });
    act(() => {
      setHidden(true);
      document.dispatchEvent(new Event('visibilitychange'));
    });
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('offers Update after a minute of waiting', () => {
    const input = document.createElement('input');
    const overdue = renderHook(() => useIsUpdateOverdue());
    open(['2'], () => {
      document.body.append(input);
      input.focus();
    });
    wait(55_000);
    expect(overdue.result.current).toBe(false);
    wait(15_000);
    expect(overdue.result.current).toBe(true);
    expect(reload).not.toHaveBeenCalled();
  });

  it('knows its own version from the page, so the first word from a new server counts', () => {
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
