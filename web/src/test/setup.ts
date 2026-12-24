import '@testing-library/jest-dom/vitest';
import { cleanup, configure } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';

// The store files a test can change, and what clears each. A file counts as loaded when something
// first imports it: its mock factory below runs then, and not before.
const resets = {
  '@/shared/board/boardStore': 'resetBoards',
  '@/shared/board/useHere': 'resetHere',
  '@/shared/board/idle/idleState': 'resetIdle',
  '@/shared/board/leaving': 'resetLeaving',
  '@/shared/board/useNumbersHidden': 'resetNumbersHidden',
  '@/shared/sounds/timers': 'resetTimers',
};
const loaded = vi.hoisted(() => new Set<string>());

function isReset(value: unknown): value is () => void {
  return typeof value === 'function';
}
vi.mock('@/shared/board/boardStore', async (original) => {
  loaded.add('@/shared/board/boardStore');
  return original();
});
vi.mock('@/shared/board/useHere', async (original) => {
  loaded.add('@/shared/board/useHere');
  return original();
});
vi.mock('@/shared/board/idle/idleState', async (original) => {
  loaded.add('@/shared/board/idle/idleState');
  return original();
});
vi.mock('@/shared/board/leaving', async (original) => {
  loaded.add('@/shared/board/leaving');
  return original();
});
vi.mock('@/shared/board/useNumbersHidden', async (original) => {
  loaded.add('@/shared/board/useNumbersHidden');
  return original();
});
vi.mock('@/shared/sounds/timers', async (original) => {
  loaded.add('@/shared/sounds/timers');
  return original();
});

// findBy and waitFor give up after 1s by default, which a box under load can
// exceed for a correct test. Headroom only: a passing wait still returns at once.
configure({ asyncUtilTimeout: 10_000 });

// jsdom lacks the browser APIs Mantine reads on mount. Stubbed per test (and
// unstubbed after) so a test that replaces one cannot leak it into the next.
beforeEach(() => {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  );
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe = vi.fn();
      unobserve = vi.fn();
      disconnect = vi.fn();
    },
  );
  Element.prototype.scrollIntoView = vi.fn();
  // No server in a test unless it stubs one with stubApi: a request fails the
  // way an unreachable server does, and the screen shows what it has.
  vi.stubGlobal(
    'fetch',
    vi.fn(() => Promise.reject(new TypeError('no server in this test'))),
  );
});

// Without vitest globals, testing-library does not register its own cleanup,
// and rendered trees pile up in document.body: a getByRole then matches an
// element an earlier case left behind and the failure names the wrong test.
afterEach(async () => {
  cleanup();
  // Only what this test file loaded is reset, and each by its own file: importing the shared/board
  // or shared/sounds index here pulled in the whole screen graph (seconds, more on a busy box)
  // inside the first test's hook, even for a test of plain data. The imports are made here, not
  // at the top: a setup file's imports load before a test file's vi.mock is in place.
  for (const [file, reset] of Object.entries(resets)) {
    if (!loaded.has(file)) continue;
    const module = (await import(/* @vite-ignore */ file)) as Record<string, unknown>;
    const clear = module[reset];
    // A reset renamed in its store, or misspelled above, would leave the store as the last test
    // left it, with every test green: so it fails here instead.
    if (!isReset(clear)) throw new Error(`${file} has no ${reset} to clear it between tests`);
    clear();
  }
  vi.unstubAllGlobals();
});
