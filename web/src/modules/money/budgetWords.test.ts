import { describe, expect, it } from 'vitest';
import { axisWords } from './budgetWords';

describe('axisWords', () => {
  it.each([
    ['none of it, in dollars', 0, 160_000, '$0'],
    ['half of it, in dollars', 50, 160_000, '$800'],
    ['all of it, in dollars', 100, 160_000, '$1,600'],
    ['half of it for a reader sent no amounts', 50, undefined, '50%'],
    ['all of it for a reader sent no amounts', 100, undefined, '100%'],
  ] as const)('says %s', (_what, percent, limit, words) => {
    expect(axisWords(percent, limit)).toBe(words);
  });
});
