/// <reference types="node" />
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

const css = readFileSync(
  path.join(process.cwd(), 'src/shared/ds/layout/TileGrid.module.css'),
  'utf8',
);

describe('the fit grid', () => {
  const block = /\.grid\[data-rows='fit'\]\s*\{([^}]*)\}/.exec(css)?.[1] ?? '';

  it('caps a row so a page with few tiles does not stretch them to the screen height', () => {
    expect(block).toMatch(/grid-auto-rows:\s*minmax\(auto,\s*calc\(/);
  });
});

describe('a board that counts its own columns', () => {
  // A 15em cell and a 1em gap per column: a board loses a column, not its layout.
  it.each([
    [2, 31],
    [3, 47],
    [4, 63],
    [5, 79],
    [6, 95],
  ])('takes %i columns from %iem of its own width', (columns, width) => {
    const rule = new RegExp(
      String.raw`@container board \(min-width: ${width}em\)\s*\{[^{]*\{\s*--sg-cols: ${columns};`,
    );
    expect(css).toMatch(rule);
  });

  // The rule at each width must leave out a board whose most is lower than its columns.
  it.each([
    [4, 79, false],
    [4, 95, false],
    [5, 95, false],
    [5, 79, true],
    [6, 95, true],
    [3, 63, false],
    [3, 47, true],
    [1, 31, false],
  ])('a board that takes at most %i, at %iem, gets the wider rule: %s', (most, width, applies) => {
    const rule = new RegExp(
      String.raw`@container board \(min-width: ${width}em\)\s*\{\s*([^{]*)\{`,
    ).exec(css);
    const selector = rule?.[1] ?? '';
    const listed = new Set(
      Array.from(selector.matchAll(/\[data-most='(\d)'\]/g), (m) => Number(m[1])),
    );
    const isReached = selector.includes(':not(') ? !listed.has(most) : listed.has(most);
    expect(isReached).toBe(applies);
  });

  it('never makes a row shorter than one unit', () => {
    const block = /\.grid\[data-fill\]\[data-rows='fit'\]\s*\{([^}]*)\}/.exec(css)?.[1] ?? '';
    expect(block).toMatch(/grid-auto-rows:\s*minmax\(\s*var\(--tile-unit\),/);
  });
});
