import { afterEach, describe, expect, it, vi } from 'vitest';
import { createPictures } from './pictures';

/**
Counts the decodes, and lets each one finish by hand.
*/
function stubDecode() {
  const decodes: (() => void)[] = [];
  Object.defineProperty(HTMLImageElement.prototype, 'decode', {
    configurable: true,
    value: () =>
      new Promise<void>((resolve) => {
        decodes.push(resolve);
      }),
  });
  return decodes;
}

afterEach(() => {
  Reflect.deleteProperty(HTMLImageElement.prototype, 'decode');
});

describe('a picture asked for again', () => {
  it.each([
    { name: 'while the wall keeps it', kept: ['a'], decodes: 1, state: 'ready' },
    { name: 'after the wall let it go', kept: ['b'], decodes: 2, state: 'loading' },
  ])('$name', async ({ kept, decodes: expected, state }) => {
    const decodes = stubDecode();
    const pictures = createPictures();
    const first = pictures.load('a');
    for (const finish of decodes) finish();
    expect(await first).toBe(true);
    pictures.keep(kept);
    void pictures.load('a');
    expect(decodes).toHaveLength(expected);
    expect(pictures.stateOf('a')).toBe(state);
  });

  it('stays forgotten when it was let go while it loaded', async () => {
    const decodes = stubDecode();
    const pictures = createPictures();
    const loading = pictures.load('a');
    pictures.keep([]);
    for (const finish of decodes) finish();
    await loading;
    expect(pictures.stateOf('a')).toBeUndefined();
  });

  it('tells its listeners when it is ready', async () => {
    const decodes = stubDecode();
    const pictures = createPictures();
    const listener = vi.fn();
    pictures.subscribe(listener);
    const loading = pictures.load('a');
    for (const finish of decodes) finish();
    await loading;
    expect(listener).toHaveBeenCalledTimes(1);
    expect(pictures.version()).toBe(1);
  });
});
