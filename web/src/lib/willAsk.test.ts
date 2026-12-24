import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

/**
`willAsk: false` takes the PIN pad away from a write: a 423 or a
`parent_needed` 403 is thrown as it is. It is for a write nobody asked for,
and it is one such write today: marking a log seen. A write a person did ask
for must open the pad, so any other file that passes it fails here and has to
be argued for in review, by adding itself to this list.

A test and not a lint rule: ESLint blocks that set `no-restricted-syntax`
replace each other whole, so a selector for one name would mean repeating
every other rule in the module block.
*/
const ALLOWED = [
  // The option itself.
  'lib/api.ts',
  'lib/useChange.ts',
  // The one write that uses it.
  'modules/me/log/useLogSeen.ts',
  // Its tests.
  'lib/parentPin.test.ts',
  'lib/willAsk.test.ts',
];

function sources(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) =>
    entry.isDirectory()
      ? sources(path.join(directory, entry.name))
      : path.join(directory, entry.name),
  );
}

describe('willAsk: false', () => {
  it('is named in the option, its one write and its tests, and nowhere else', () => {
    // Tests run from web/.
    const root = path.join(process.cwd(), 'src');
    const found = sources(root)
      .filter((file) => /\.tsx?$/.test(file))
      .filter((file) => readFileSync(file, 'utf8').includes('willAsk'))
      .map((file) => path.relative(root, file))
      .toSorted((a, b) => a.localeCompare(b));
    expect(found).toEqual(ALLOWED.toSorted((a, b) => a.localeCompare(b)));
  });
});
