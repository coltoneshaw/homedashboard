import { describe, expect, it } from 'vitest';
import { weekName } from './weekName';

describe('weekName', () => {
  it.each([
    { name: 'this week, alone', monday: '2026-12-21', words: 'This week' },
    {
      name: 'next week, across the year end',
      monday: '2026-12-28',
      words: 'Next week · Dec 28 to Jan 3',
    },
    { name: 'last week, in one month', monday: '2026-12-14', words: 'Last week · Dec 14 to 20' },
    { name: 'two weeks out, the dates only', monday: '2027-01-04', words: 'Jan 4 to 10' },
    { name: 'a long way back, the dates only', monday: '2026-11-02', words: 'Nov 2 to 8' },
  ])('says $name', ({ monday, words }) => {
    expect(weekName(monday, '2026-12-21')).toBe(words);
  });

  it('names the week after the year end as next week', () => {
    expect(weekName('2027-01-04', '2026-12-28')).toBe('Next week · Jan 4 to 10');
  });
});
