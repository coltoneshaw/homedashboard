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

  it('never makes a row shorter than one unit', () => {
    const block = /\.grid\[data-fill\]\[data-rows='fit'\]\s*\{([^}]*)\}/.exec(css)?.[1] ?? '';
    expect(block).toMatch(/grid-auto-rows:\s*minmax\(\s*var\(--tile-unit\),/);
  });
});
