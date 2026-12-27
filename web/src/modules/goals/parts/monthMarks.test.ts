import { describe, expect, it } from 'vitest';
import { isMonthMark } from './monthMarks';

const days = [
  { on: '2026-10-30' },
  { on: '2026-10-31' },
  { on: '2026-11-01' },
  { on: '2026-11-02' },
];

describe('isMonthMark', () => {
  it.each([
    { index: 0, expected: true, why: 'the first day' },
    { index: 1, expected: false, why: 'a day inside a month' },
    { index: 2, expected: true, why: 'a new month' },
    { index: 3, expected: true, why: 'the latest day' },
  ])('$why is $expected', ({ index, expected }) => {
    expect(isMonthMark(days, index)).toBe(expected);
  });
});
