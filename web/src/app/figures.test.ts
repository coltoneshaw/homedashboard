import { describe, expect, it } from 'vitest';

// Every module's source, tests left out: what a screen draws.
const sources = import.meta.glob<string>(
  ['../modules/**/*.{ts,tsx}', '!../modules/**/*.test.{ts,tsx}'],
  { query: '?raw', import: 'default', eager: true },
);

const FORMATS = /\.toLocaleString\(|Intl\.NumberFormat|\.toFixed\(/;
const DRAWS_FIGURE = /import\s*{[^}]*\bFigure\b[^}]*}\s*from\s*'@\/shared\/ds'/;

describe('figures', () => {
  it('has every module that formats a number for display draw it through Figure', () => {
    // A cheap guard so the eye at the top of the wall reaches every amount. It
    // changes how the screen looks; the numbers are still in the browser.
    expect(Object.keys(sources).length).toBeGreaterThan(0);
    const without = Object.entries(sources)
      .filter(([, source]) => FORMATS.test(source) && !DRAWS_FIGURE.test(source))
      .map(([path]) => path);
    expect(without, 'format a number and draw it with <Figure> from @/shared/ds').toEqual([]);
  });
});
