import { describe, expect, it } from 'vitest';
import { axisWords } from './budgetWords';

describe('axisWords', () => {
  it.each([
    ['none of it, in dollars', 0, 160_000, false, '$0'],
    ['half of it, in dollars', 50, 160_000, false, '$800'],
    ['all of it, in dollars', 100, 160_000, false, '$1,600'],
    ['half of it for a reader sent no amounts', 50, undefined, false, '50%'],
    ['all of it for a reader sent no amounts', 100, undefined, true, '100%'],
    ['half of it in shares while numbers are hidden', 50, 160_000, true, '50%'],
    ['none of it in shares while numbers are hidden', 0, 160_000, true, '0%'],
  ] as const)('says %s', (_what, percent, limit, isHidden, words) => {
    expect(axisWords(percent, limit, isHidden)).toBe(words);
  });
});
