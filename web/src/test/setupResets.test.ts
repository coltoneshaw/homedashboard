import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

/**
The shared afterEach in setup.ts clears a store only when the test file loaded it, and learns that
from a `vi.mock` flag on the store's own file. A store under shared/ with a `reset…` function and no
flag would never be cleared between tests, and a later test would see what an earlier one left. So
this lists every such file and holds setup.ts to naming each one in its `resets` and mocking it.

To add a store: write its `export function resetX()`, then add its file to `resets` in setup.ts and
a `vi.mock` with the same line as the others. This test fails until both are there.
*/
function sources(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) =>
    entry.isDirectory()
      ? sources(path.join(directory, entry.name))
      : path.join(directory, entry.name),
  );
}

describe('the stores setup.ts resets', () => {
  it('names every store file under shared/ that has a reset, and mocks it to flag its load', () => {
    // Tests run from web/.
    const root = path.join(process.cwd(), 'src');
    const withReset = sources(path.join(root, 'shared'))
      .filter((file) => /\.tsx?$/.test(file) && !/\.test\.tsx?$/.test(file))
      .filter((file) => /export function reset[A-Z]/.test(readFileSync(file, 'utf8')))
      .map((file) => `@/${path.relative(root, file).replace(/\.tsx?$/, '')}`)
      .toSorted((a, b) => a.localeCompare(b));
    const setup = readFileSync(path.join(root, 'test', 'setup.ts'), 'utf8');
    const named = Array.from(
      setup.matchAll(/^ {2}'(@\/[^']+)': 'reset\w+',$/gm),
      (match) => match[1] ?? '',
    );
    const mocked = Array.from(
      setup.matchAll(/^vi\.mock\('(@\/[^']+)'/gm),
      (match) => match[1] ?? '',
    );
    expect(named.toSorted((a, b) => a.localeCompare(b))).toEqual(withReset);
    expect(mocked.toSorted((a, b) => a.localeCompare(b))).toEqual(withReset);
  });
});
