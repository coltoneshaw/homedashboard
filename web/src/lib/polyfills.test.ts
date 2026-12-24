import { describe, expect, it } from 'vitest';
import { installPolyfills, polyfills } from './polyfills';
import type { PolyfillTargets } from './polyfills';

const numbers = [3, 1, 20, 2];
// The polyfill, called the way the browser calls a method: on the thing itself.
function call(name: keyof typeof polyfills, self: unknown, ...given: unknown[]): unknown {
  return Reflect.apply(polyfills[name].use, self, given);
}

const textOrder = (a: number, b: number) => String(a).localeCompare(String(b));
const sparse = [3, undefined, 1];
const byLength = (a: string, b: string) => a.length - b.length;
const words = ['ccc', 'a', 'bb', 'dddd'];

const byText = (a: string, b: string) => a.localeCompare(b);

function bare(): PolyfillTargets {
  return { array: {}, string: {}, object: {}, intl: {} };
}

// Each row calls the polyfill and the browser's own method with the same input.
const sameAsNative: { name: string; ours: () => unknown; native: () => unknown }[] = [
  ...[textOrder, (a: number, b: number) => b - a].map((compare, row) => ({
    name: `toSorted, compare ${row + 1}`,
    ours: () => call('toSorted', numbers, compare),
    native: () => numbers.toSorted(compare),
  })),
  {
    name: 'toSorted with words',
    ours: () => call('toSorted', words, byLength),
    native: () => words.toSorted(byLength),
  },
  {
    name: 'toSorted with a hole',
    ours: () => call('toSorted', sparse, textOrder),
    native: () => sparse.toSorted(textOrder as never),
  },
  {
    name: 'toReversed',
    ours: () => call('toReversed', numbers),
    native: () => numbers.toReversed(),
  },
  {
    name: 'toReversed of nothing',
    ours: () => call('toReversed', []),
    native: () => [].toReversed(),
  },
  ...[[1, 2], [1, 0, 99, 98], [-1, 1], [2], [], [10, 1, 5], [0, 100]].map((given) => ({
    name: `toSpliced(${given.join(', ')})`,
    ours: () => call('toSpliced', numbers, ...given),
    native: () => numbers.toSpliced(...(given as [number, number])),
  })),
  ...[(n: number) => n > 1, (n: number) => n > 100, (n: number) => n === 3].flatMap((test, row) => [
    {
      name: `findLast, test ${row + 1}`,
      ours: () => call('findLast', numbers, test),
      native: () => numbers.findLast((item) => test(item)),
    },
    {
      name: `findLastIndex, test ${row + 1}`,
      ours: () => call('findLastIndex', numbers, test),
      native: () => numbers.findLastIndex((item) => test(item)),
    },
  ]),
  {
    name: 'findLast sees the index',
    ours: () => call('findLast', numbers, (_n: number, index: number) => index === 1),
    native: () => numbers.findLast((_n, index) => index === 1),
  },
  ...[0, 1, -1, -4, -5, 4, 1.9, -1.9, NaN, 2 ** 40].flatMap((index) => [
    {
      name: `array.at(${index})`,
      ours: () => call('at', numbers, index),
      native: () => numbers.at(index),
    },
    {
      name: `string.at(${index})`,
      ours: () => call('at', 'wall', index),
      native: () => 'wall'.at(index),
    },
  ]),
  ...[
    { target: { a: 1 }, key: 'a' },
    { target: { a: 1 }, key: 'b' },
    { target: { a: 1 }, key: 'toString' },
    { target: Object.create({ inherited: 1 }) as object, key: 'inherited' },
    { target: [1], key: 0 },
    { target: 'abc', key: 'length' },
  ].map(({ target, key }) => ({
    name: `Object.hasOwn(${JSON.stringify(target)}, ${String(key)})`,
    ours: () => polyfills.hasOwn.use(target, key),
    native: () => Reflect.apply(Object.hasOwn, Object, [target, key]) as boolean,
  })),
];

describe('the polyfills', () => {
  it.each(sameAsNative)('$name gives the browser’s answer', ({ ours, native }) => {
    expect(ours()).toEqual(native());
  });

  it('never changes the array it was called on', () => {
    const before = [...numbers];
    call('toSorted', numbers);
    call('toReversed', numbers);
    call('toSpliced', numbers, 0, 2);
    expect(numbers).toEqual(before);
  });

  it.each([
    { name: 'findLast', run: () => call('findLast', numbers, 5) },
    { name: 'findLastIndex', run: () => call('findLastIndex', numbers, 5) },
    { name: 'hasOwn of null', run: () => polyfills.hasOwn.use(null, 'a') },
    { name: 'hasOwn of undefined', run: () => polyfills.hasOwn.use(undefined, 'a') },
  ])('$name refuses what the browser refuses', ({ run }) => {
    expect(run).toThrow(TypeError);
  });

  it('answers no time zone list rather than throwing', () => {
    expect(polyfills.supportedValuesOf.use()).toEqual([]);
  });
});

const own = () => 'the browser’s';

describe('putting them on a browser that lacks them', () => {
  it('adds every method, and they work', () => {
    const targets = bare();
    const added = installPolyfills(targets);
    expect(added.toSorted(byText)).toEqual(
      [
        'at',
        'at',
        'findLast',
        'findLastIndex',
        'hasOwn',
        'supportedValuesOf',
        'toReversed',
        'toSorted',
        'toSpliced',
      ].toSorted(byText),
    );
    const array = Object.create(targets.array, {}) as typeof numbers;
    Object.assign(array, { 0: 3, 1: 1, 2: 2, length: 3 });
    expect((array as unknown as { toSorted(): number[] }).toSorted()).toEqual([1, 2, 3]);
    expect((array as unknown as { at(index: number): number }).at(-1)).toBe(2);
  });

  it('adds nothing a browser already has', () => {
    const targets = bare();
    Object.assign(targets.array, { toSorted: own, at: own });
    Object.assign(targets.string, { at: own });
    installPolyfills(targets);
    expect((targets.array as { toSorted: unknown }).toSorted).toBe(own);
    expect((targets.array as { at: unknown }).at).toBe(own);
    expect((targets.string as { at: unknown }).at).toBe(own);
    expect((targets.array as { toReversed: unknown }).toReversed).toBeTypeOf('function');
  });

  it('leaves the new methods out of for-in loops, as the browser does', () => {
    const targets = bare();
    installPolyfills(targets);
    expect(Object.keys(targets.array)).toEqual([]);
  });
});
