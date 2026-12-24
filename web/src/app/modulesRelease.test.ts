import { afterEach, describe, expect, it, vi } from 'vitest';
import { modules } from './modules';

describe('the module list', () => {
  afterEach(() => {
    vi.unstubAllEnvs();
    vi.resetModules();
  });

  it('has the design gallery in a dev build', () => {
    expect(modules.some((m) => m.id === 'design')).toBe(true);
  });

  it('has no design gallery in a release build', async () => {
    vi.stubEnv('DEV', false);
    vi.resetModules();
    const release = await import('./modules');
    expect(release.modules.some((m) => m.id === 'design')).toBe(false);
    // Every module is imported afresh, which is slow on a busy machine.
  }, 60_000);
});
