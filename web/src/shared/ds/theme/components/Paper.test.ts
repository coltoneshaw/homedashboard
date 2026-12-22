/// <reference types="node" />
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

const css = readFileSync(
  path.join(process.cwd(), 'src/shared/ds/theme/components/Paper.module.css'),
  'utf8',
);

describe('a dashed panel (the Notice behind empty, loading and error)', () => {
  const block = /&\[data-variant='dashed'\]\s*\{([^}]*)\}/.exec(css)?.[1] ?? '';

  it('keeps the colours of the tile it sits on, so it reads on a dark tile', () => {
    expect(block).toContain('--mantine-color-text: inherit');
    expect(block).toContain('--mantine-color-dimmed: inherit');
  });

  it('draws its dashes in the text colour, not a fixed light-tile border', () => {
    expect(block).toMatch(/border-color:\s*color-mix\([^)]*currentcolor/);
  });
});
