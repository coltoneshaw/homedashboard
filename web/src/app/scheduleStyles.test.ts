/// <reference types="node" />
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';

const web = process.cwd();
const components = path.join(web, 'node_modules/@mantine/schedule/esm/components');
const config = readFileSync(path.join(web, 'vite.config.ts'), 'utf8');
const listed = new Set<string>();
const listText = /const scheduleParts = \[([^\]]*)\]/.exec(config)?.[1] ?? '';
for (const [, name = ''] of listText.matchAll(/'(\w+)'/g)) listed.add(name);
const scheduleImport = /import\s*\{([^}]*)\}\s*from\s*'@mantine\/schedule'/g;
const partImport = /from\s*["']\.\.\/(\w+)\//g;

function filesIn(directory: string, ending: RegExp): string[] {
  const files: string[] = [];
  const entries = readdirSync(directory, { withFileTypes: true });
  for (const entry of entries) {
    const file = path.join(directory, entry.name);
    if (entry.isDirectory()) files.push(...filesIn(file, ending));
    else if (ending.test(entry.name) && !entry.name.includes('.test.')) files.push(file);
  }
  return files;
}

// A part with styles of its own.
const isPart = (name: string) =>
  name !== '' &&
  existsSync(path.join(components, name)) &&
  filesIn(path.join(components, name), /\.module\.css\.mjs$/).length > 0;

function importedParts(): string[] {
  const names = new Set<string>();
  const files = filesIn(path.join(web, 'src'), /\.tsx?$/);
  for (const file of files) {
    const matches = readFileSync(file, 'utf8').matchAll(scheduleImport);
    for (const match of matches) {
      const imported = (match[1] ?? '').split(',');
      for (const name of imported) {
        const [part = ''] = name
          .trim()
          .replace(/^type\s+/, '')
          .split(/\s+as\s+/, 1);
        if (isPart(part)) names.add(part);
      }
    }
  }
  return [...names].toSorted((a, b) => a.localeCompare(b));
}

// What a listed part draws inside it, from its own imports.
function drawnInside(): [string, string][] {
  const pairs: [string, string][] = [];
  for (const part of listed) {
    const files = filesIn(path.join(components, part), /\.mjs$/);
    for (const file of files) {
      const matches = readFileSync(file, 'utf8').matchAll(partImport);
      for (const [, inner = ''] of matches) {
        if (isPart(inner) && pairs.every(([, seen]) => seen !== inner)) pairs.push([part, inner]);
      }
    }
  }
  return pairs;
}

describe('schedule styles', () => {
  it.each(importedParts())('keep the styles of %s, which the app imports', (part) => {
    expect(listed).toContain(part);
  });

  it.each(drawnInside())('keep the styles of what %s draws inside it, %s', (_, inner) => {
    expect(listed).toContain(inner);
  });
});
