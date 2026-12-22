import { vi } from 'vitest';

/**
Holds every write the page sends until `release` is called, so a test can tap again while the first is still on its way. Call it after `stubApi` and before the screen renders.
*/
export function holdWrites() {
  const real = fetch;
  let isReleased = false;
  vi.stubGlobal('fetch', async (input: RequestInfo | URL, init?: RequestInit) => {
    if (init?.method !== undefined && init.method !== 'GET') {
      await vi.waitUntil(() => isReleased);
    }
    return real(input, init);
  });
  return {
    release: () => {
      isReleased = true;
    },
  };
}
