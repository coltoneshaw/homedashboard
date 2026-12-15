import snippets from './usage.txt?raw';

/**
How each part on the design page is written in a screen, keyed by the name
shown on the page. The snippets live in usage.txt, one per "### Name" heading.
*/
export const usage: ReadonlyMap<string, string> = new Map(
  snippets
    .split(/^### /m)
    .filter((entry) => entry.trim() !== '')
    .map((entry) => {
      const [name = '', ...lines] = entry.split('\n');
      return [name.trim(), lines.join('\n').trim()];
    }),
);

/**
Parts that are plain Mantine, themed: imported from Mantine, not from the design system.
*/
export const fromMantine: ReadonlySet<string> = new Set(['Title and Text', 'Button', 'Badge']);
