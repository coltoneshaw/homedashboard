import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';
import { resetSampleStores } from '@/lib/sampleStore';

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
afterEach(() => {
  cleanup();
  resetSampleStores();
  vi.unstubAllGlobals();
});
