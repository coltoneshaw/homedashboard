/**
The newer built-in methods the app calls, for a browser that is a few years
old. Imported first in the app's entry, so each one exists before any other
code runs. A method the browser already has is never touched.

Only what the source calls is here: `toSorted`, `toReversed`, `toSpliced`,
`findLast`, `findLastIndex`, `at` (arrays and strings) and `Object.hasOwn`.
`Intl.supportedValuesOf` is the one exception to "the same as the browser's":
without it the answer is an empty list, so the time zone list shows only the
screen's own zone. Each is tested against the native result.

With these the app runs on Safari 14.1 and Chrome 85 (the syntax it is built
in). Safari 16.4 and Chrome 111 and newer draw all of it.
*/

/**
The part of a string or an array `at` reads: a length and indexes.
*/
interface Indexed {
  readonly length: number;
  readonly [index: number]: unknown;
}

function toSorted<T>(this: ArrayLike<T>, compare?: (a: T, b: T) => number): T[] {
  // eslint-disable-next-line unicorn/no-array-sort -- sorting the copy is the polyfill
  return Array.from(this).sort(compare);
}

function toReversed<T>(this: ArrayLike<T>): T[] {
  // eslint-disable-next-line unicorn/no-array-reverse -- reversing the copy is the polyfill
  return Array.from(this).reverse();
}

function toSpliced<T>(this: ArrayLike<T>, ...given: unknown[]): T[] {
  const copy = Array.from(this);
  Reflect.apply(Array.prototype.splice, copy, given);
  return copy;
}

function findLastIndex<T>(
  this: ArrayLike<T>,
  test: (item: T, index: number, list: ArrayLike<T>) => unknown,
  thisArgument?: unknown,
): number {
  if (typeof test !== 'function') throw new TypeError('findLastIndex needs a function');
  for (let index = this.length - 1; index >= 0; index -= 1) {
    if (Reflect.apply(test, thisArgument, [this[index], index, this])) return index;
  }
  return -1;
}

function findLast<T>(
  this: ArrayLike<T>,
  test: (item: T, index: number, list: ArrayLike<T>) => unknown,
  thisArgument?: unknown,
): T | undefined {
  const index = Reflect.apply(findLastIndex, this, [test, thisArgument]);
  if (index < 0) return;
  return this[index];
}

function at(this: Indexed | string, index: number): unknown {
  const whole = Math.trunc(index) || 0;
  const place = whole < 0 ? this.length + whole : whole;
  return place < 0 || place >= this.length ? undefined : this[place];
}

function hasOwn(target: unknown, key: PropertyKey): boolean {
  if (target === null || target === undefined) {
    throw new TypeError('Cannot convert undefined or null to object');
  }
  return Object.prototype.hasOwnProperty.call(new Object(target), key);
}

function supportedValuesOf(): string[] {
  return [];
}

/**
What each polyfill is, and where it goes. `on` names the object it is put on.
*/
export const polyfills = {
  toSorted: { on: 'array', use: toSorted },
  toReversed: { on: 'array', use: toReversed },
  toSpliced: { on: 'array', use: toSpliced },
  findLast: { on: 'array', use: findLast },
  findLastIndex: { on: 'array', use: findLastIndex },
  at: { on: 'array', use: at },
  hasOwn: { on: 'object', use: hasOwn },
  supportedValuesOf: { on: 'intl', use: supportedValuesOf },
} as const;

/**
The objects the polyfills are put on: the real ones, or stand-ins in a test.
*/
export interface PolyfillTargets {
  array: object;
  string: object;
  object: object;
  intl: object;
}

/**
Puts each missing method on its object, not enumerable, as the browser does.
`at` goes on arrays and on strings. Returns the names it added.
*/
export function installPolyfills(targets: PolyfillTargets): string[] {
  const added: string[] = [];
  const put = (target: object, name: string, value: unknown) => {
    // eslint-disable-next-line unicorn/no-computed-property-existence-check -- is it there already
    if (name in target) return;
    Object.defineProperty(target, name, { value, writable: true, configurable: true });
    added.push(name);
  };
  for (const [name, { on, use }] of Object.entries(polyfills)) {
    put(targets[on as keyof PolyfillTargets], name, use);
    if (name === 'at') put(targets.string, name, use);
  }
  return added;
}

installPolyfills({
  array: Array.prototype,
  string: String.prototype,
  object: Object,
  intl: Intl,
});
