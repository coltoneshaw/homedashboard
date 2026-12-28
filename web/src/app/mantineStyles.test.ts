/// <reference types="node" />
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

const web = process.cwd();
const styles = path.join(web, 'node_modules/@mantine/core/styles');
const listed = readFileSync(path.join(web, 'src/app/mantineStyles.ts'), 'utf8');
const coreImport = /import\s*\{([^}]*)\}\s*from\s*'@mantine\/core'/g;

function sources(directory: string): string[] {
  const files: string[] = [];
  const entries = readdirSync(directory, { withFileTypes: true });
  for (const entry of entries) {
    const file = path.join(directory, entry.name);
    if (entry.isDirectory()) files.push(...sources(file));
    else if (/\.tsx?$/.test(entry.name) && !entry.name.includes('.test.')) files.push(file);
  }
  return files;
}

function partsUsed(): string[] {
  const names = new Set<string>();
  const files = sources(path.join(web, 'src'));
  for (const file of files) {
    const matches = readFileSync(file, 'utf8').matchAll(coreImport);
    for (const match of matches) {
      const imported = (match[1] ?? '').split(',');
      for (const name of imported) {
        const [part = ''] = name
          .trim()
          .replace(/^type\s+/, '')
          .split(/\s+as\s+/, 1);
        if (part !== '') names.add(part);
      }
    }
  }
  return [...names]
    .filter((name) => existsSync(path.join(styles, `${name}.css`)))
    .toSorted((a, b) => a.localeCompare(b));
}

describe('Mantine styles', () => {
  it.each(partsUsed())('load the styles of %s, which the app imports', (part) => {
    expect(listed).toContain(`'@mantine/core/styles/${part}.css'`);
  });

  it.each(['baseline', 'default-css-variables', 'global'])('load %s', (base) => {
    expect(listed).toContain(`'@mantine/core/styles/${base}.css'`);
  });
});
