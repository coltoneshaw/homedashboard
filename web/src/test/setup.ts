import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';
import { resetActivity } from '@/lib/activity';
import { FakeEventSource } from './fakeEventSource';
import { resetStubSession } from './stubSession';

// jsdom lacks the browser APIs Mantine and the shell read on mount. Stubbed per
// test (and unstubbed after) so a test that replaces one cannot leak it into
// the next.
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

  // The live stream: tests play the server through FakeEventSource.latest().
  vi.stubGlobal('EventSource', FakeEventSource);

  // A voice that records what it was asked to say.
  vi.stubGlobal('speechSynthesis', { speak: vi.fn(), cancel: vi.fn() });
  vi.stubGlobal(
    'SpeechSynthesisUtterance',
    class {
      readonly text: string;
      constructor(text: string) {
        this.text = text;
      }
    },
  );
});

// Without vitest globals, testing-library does not register its own cleanup,
// and rendered trees pile up in document.body: a getByRole then matches an
// element an earlier case left behind and the failure names the wrong test.
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  FakeEventSource.instances = [];
  resetActivity();
  resetStubSession();
});
