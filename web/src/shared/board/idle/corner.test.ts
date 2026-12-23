import { describe, expect, it } from 'vitest';
import { cornerAt } from './corner';

describe('the corner the clock sits in', () => {
  it.each([
    [0, 'bottom-left'],
    [59, 'bottom-left'],
    [60, 'top-left'],
    [119, 'top-left'],
    [120, 'top-right'],
    [179, 'top-right'],
    [180, 'bottom-left'],
    [18 * 60, 'bottom-left'],
    [23 * 60 + 59, 'top-right'],
  ])('at %i minutes past midnight is %s', (minutes, corner) => {
    expect(cornerAt(minutes)).toBe(corner);
  });

  it('is never the corner of the hint', () => {
    for (let minutes = 0; minutes < 24 * 60; minutes += 1) {
      expect(cornerAt(minutes)).not.toBe('bottom-right');
    }
  });
});
