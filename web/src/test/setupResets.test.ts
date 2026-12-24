import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

/**
The shared afterEach in setup.ts clears a store only when the test file loaded it, and learns that
from a `vi.mock` flag on the store's own file. A store under shared/ with a `reset…` function and no
flag would never be cleared between tests, and a later test would see what an earlier one left. So
this lists every such file and holds setup.ts to naming each one in its `resets` and mocking it.

To add a store: write its `export function resetX()`, then add its file and `resetX` to `resets` in
setup.ts and a `vi.mock` with the same line as the others. This test fails until both are there,
and when a reset is renamed or a file has two. The afterEach itself throws when a named reset is
missing from its module.
*/
function sources(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) =>
    entry.isDirectory()
      ? sources(path.join(directory, entry.name))
      : path.join(directory, entry.name),
  );
}

function byName(a: string, b: string): number {
  return a.localeCompare(b);
}

describe('the stores setup.ts resets', () => {
  it('names every reset under shared/ by its file and name, and mocks each file to flag its load', () => {
    // Tests run from web/.
    const root = path.join(process.cwd(), 'src');
    // Each store file and each reset it exports, as "file reset": a file with two resets is two
    // pairs, and a renamed reset no longer matches what setup.ts names.
    const exported = sources(path.join(root, 'shared'))
      .filter((file) => /\.tsx?$/.test(file) && !/\.test\.tsx?$/.test(file))
      .flatMap((file) => {
        const name = `@/${path.relative(root, file).replace(/\.tsx?$/, '')}`;
        return Array.from(
          readFileSync(file, 'utf8').matchAll(/export function (reset[A-Z]\w*)/g),
          (match) => `${name} ${match[1] ?? ''}`,
        );
      })
      .toSorted(byName);
    const setup = readFileSync(path.join(root, 'test', 'setup.ts'), 'utf8');
    const named = Array.from(
      setup.matchAll(/^ {2}'(@\/[^']+)': '(reset\w+)',$/gm),
      (match) => `${match[1] ?? ''} ${match[2] ?? ''}`,
    );
    const mocked = Array.from(
      setup.matchAll(/^vi\.mock\('(@\/[^']+)'/gm),
      (match) => match[1] ?? '',
    );
    expect(named.toSorted(byName)).toEqual(exported);
    const files = [...new Set(exported.map((pair) => pair.split(' ', 1)[0] ?? ''))];
    expect(mocked.toSorted(byName)).toEqual(files);
  });
});
