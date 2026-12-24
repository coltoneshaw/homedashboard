/// <reference types="node" />
import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { notFittingYet } from '@/shared/board';
import { modules } from './modules';

/*
Every board page fits its window: whole tiles only, pages with dots when it
does not all fit (the owner's choice, q234). `BoardPage` fits unless a page
opts out, so a new board cannot forget it. This reads every module's pages
from the registry: a page that opts out says why on the line above
(`// fits off: ...`), and a page that composes `Board` itself passes `fits`.
A module listed in `app/modules.ts` is picked up here; it cannot opt out of
being read.
*/

const modulesDirectory = path.resolve(__dirname, '../modules');

/**
Every component source of a module, tests left out.
*/
function sourcesOf(directory: string): { file: string; text: string }[] {
  return readdirSync(directory, { recursive: true, encoding: 'utf8' })
    .filter((file) => file.endsWith('.tsx') && !file.includes('.test.'))
    .map((file) => ({ file, text: readFileSync(path.join(directory, file), 'utf8') }));
}

/**
The faults in one source: a board page turned off without a reason, or a
board composed by hand that does not fit.
*/
function faultsIn(text: string): string[] {
  const faults: string[] = [];
  const lines = text.split('\n');
  for (const [at, line] of lines.entries()) {
    if (/\bfits=\{false\}/.test(line) && !/\/\/ fits off: \S/.test(lines[at - 1] ?? '')) {
      faults.push(`line ${String(at + 1)}: turned off with no "// fits off: why" above it`);
    }
  }
  // A Board element and its props, up to the end of its opening tag.
  for (const match of text.matchAll(/<Board\b([^>]*?)\/?>/gs)) {
    const attributes = match[1] ?? '';
    if (/\bfits\b/.test(attributes)) continue;
    const line = text.slice(0, match.index).split('\n').length;
    faults.push(`line ${String(line)}: a Board composed by hand without fits`);
  }
  return faults;
}

describe('every board page fits its window', () => {
  const owners = [...new Set(modules.map((module) => module.id))];

  it.each(owners)('%s', (id) => {
    const faults = sourcesOf(path.join(modulesDirectory, id)).flatMap(({ file, text }) =>
      faultsIn(text).map((fault) => `${file} ${fault}`),
    );
    expect(faults).toEqual([]);
  });

  it('BoardPage fits unless a page says otherwise', () => {
    const text = readFileSync(path.resolve(__dirname, '../shared/board/BoardPage.tsx'), 'utf8');
    expect(text).toMatch(/^ {2}fits = true,$/m);
  });

  // Temporary, and held so it cannot grow: the follow-up that steps House and
  // Meals down deletes the list and this row.
  it('only House and Meals wait, each with a reason', () => {
    expect(Object.keys(notFittingYet).toSorted((a, b) => a.localeCompare(b))).toEqual([
      'house',
      'meals',
    ]);
    for (const why of Object.values(notFittingYet))
      expect(why).toMatch(/follow-up after pull request \d+/);
  });

  it('a board a parent made', () => {
    const text = readFileSync(path.resolve(__dirname, 'MadeBoardPage.tsx'), 'utf8');
    expect(faultsIn(text)).toEqual([]);
  });

  // The rule itself: what the check above refuses.
  it.each([
    {
      name: 'a page that keeps the default',
      text: '<BoardPage board="x" defaults={d} />',
      faults: 0,
    },
    {
      name: 'off with a reason',
      text: '// fits off: a sheet of one list\n<BoardPage fits={false} />',
      faults: 0,
    },
    { name: 'off with no reason', text: '<BoardPage fits={false} />', faults: 1 },
    {
      name: 'a Board composed by hand that fits',
      text: '<Board\n  layout={l}\n  fits\n/>',
      faults: 0,
    },
    {
      name: 'a Board composed by hand that does not',
      text: '<Board layout={l} isArranging={a} />',
      faults: 1,
    },
  ])('$name: $faults faults', ({ text, faults }) => {
    expect(faultsIn(text)).toHaveLength(faults);
  });
});
