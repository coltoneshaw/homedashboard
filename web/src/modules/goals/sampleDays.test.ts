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

describe('the week marks have one day marked now', () => {
  it.each([
    { name: 'a Monday', today: '2026-12-14', index: 0 },
    { name: 'a Thursday', today: '2026-12-17', index: 3 },
    { name: 'a Friday', today: '2026-12-18', index: 4 },
    { name: 'a Sunday', today: '2026-12-20', index: 6 },
  ])('$name: only today is now', ({ today, index }) => {
    const weekly = goalsOn(sampleGoals, today).filter(
      (goal) => goal.progress.kind === 'rhythm' && goal.progress.marks.length === 7,
    );
    expect(weekly.length).toBeGreaterThan(0);
    for (const goal of weekly) {
      const marks = goal.progress.kind === 'rhythm' ? goal.progress.marks : [];
      const now = marks.map((mark, at) => (mark.state === 'now' ? at : -1)).filter((at) => at >= 0);
      expect(now).toEqual([index]);
    }
  });
});
