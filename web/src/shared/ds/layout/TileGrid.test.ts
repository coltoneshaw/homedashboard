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
