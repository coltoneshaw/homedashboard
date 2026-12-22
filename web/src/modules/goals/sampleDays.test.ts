import { describe, expect, it } from 'vitest';
import { sampleGoals } from './goalsFixtures';
import { goalsOn } from './sampleDays';

const days = [
  { name: 'a Monday', today: '2026-12-14', sleeps: 11, due: 'Friday, December 25', month: 'D' },
  { name: 'a Tuesday', today: '2026-12-22', sleeps: 3, due: 'Friday, December 25', month: 'D' },
  { name: 'a Sunday', today: '2026-12-27', sleeps: 363, due: 'Saturday, December 25', month: 'D' },
  {
    name: 'a day in March',
    today: '2027-03-03',
    sleeps: 297,
    due: 'Saturday, December 25',
    month: 'M',
  },
];

describe('the sample goals follow the clock', () => {
  it.each(days)('$name: Christmas counts the sleeps from today', ({ today, sleeps, due }) => {
    const christmas = goalsOn(sampleGoals, today).find((goal) => goal.id === 'g-christmas');
    expect(christmas?.progress).toMatchObject({ kind: 'countdown', count: sleeps });
    expect(christmas?.due).toBe(due);
  });

  it.each(days)('$name: a month by month goal is on this month', ({ today }) => {
    const month = Number(today.slice(5, 7)) - 1;
    const date = goalsOn(sampleGoals, today).find((goal) => goal.id === 'g-date');
    const marks = date?.progress.kind === 'time' ? date.progress.marks : [];
    expect(marks.findIndex((mark) => mark.state === 'now')).toBe(month);
  });
});
