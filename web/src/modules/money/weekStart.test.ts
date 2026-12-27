import { describe, expect, it } from 'vitest';
import { weekStartOf } from './budgetFacts';

// December 2026 starts on a Tuesday.
describe('weekStartOf', () => {
  it.each([
    ['a Monday is its own start', 14, 14],
    ['a Wednesday starts two days back', 16, 14],
    ['a Sunday starts six days back', 20, 14],
    ['the 1st starts in the month before', 1, 0],
  ])('%s', (_, day, start) => {
    expect(weekStartOf({ month: '2026-12-01', day })).toBe(start);
  });
});
