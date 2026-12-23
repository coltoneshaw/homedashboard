import { afterEach, describe, expect, it, vi } from 'vitest';

describe('the module list', () => {
  afterEach(() => {
    vi.unstubAllEnvs();
    vi.resetModules();
  });

  it.each([
    ['a dev build', true, true],
    ['a release build', false, false],
  ])(
    'in %s has the design gallery: %s',
    async (_name, isDevelopment, has) => {
      vi.stubEnv('DEV', isDevelopment);
      vi.resetModules();
      const { modules } = await import('./modules');
      expect(modules.some((m) => m.id === 'design')).toBe(has);
      // Every module is imported afresh, which is slow on a busy machine.
    },
    90_000,
  );
});
