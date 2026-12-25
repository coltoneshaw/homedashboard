import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

/**
`willAsk: false` takes the PIN pad away from a write: a 423 or a
`parent_needed` 403 is thrown as it is. It is for a write nobody asked for,
and it is four today: marking a log seen, asking a goal type's module about a
pick, and asking Talk what a typed sentence means, and Talk hearing one spoken sentence. A write a person did ask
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
  // The writes that use it.
  'modules/me/log/useLogSeen.ts',
  // A POST that only asks: it changes nothing, and nobody pressed it (the form asks while it is
  // filled in), so a locked screen gets no answer and no PIN pad. Saving the goal is the write
  // a person asked for, and that one opens the pad.
  'modules/goals/api/useOfferCheck.ts',
  // A POST that only asks what a typed sentence means: it changes nothing, and a locked wall may
  // use it, so it never opens a PIN pad. Adding what was kept is the write a person asked for,
  // and that one opens the pad.
  'modules/voice/useVoice.ts',
  // A POST that hears one recording on the home server and changes nothing: a locked wall may use
  // it, so it never opens a PIN pad. Adding what was heard is the write a person asked for.
  'modules/voice/useListen.ts',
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
  it('is named in the option, the writes that use it and its tests, and nowhere else', () => {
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
