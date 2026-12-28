import { describe, expect, it } from 'vitest';
import { personLogEntry } from '@/test/wireFixtures';
import { daysOf } from './days';

const zone = 'America/Chicago';
const today = '2027-01-04';

describe('daysOf', () => {
  it.each([
    {
      name: 'newest first',
      at: ['2027-01-04T15:00:00Z', '2027-01-04T14:00:00Z', '2027-01-03T15:00:00Z'],
      want: [
        ['Today', 2],
        ['Yesterday', 1],
      ],
    },
    {
      name: 'a late entry for today after older days',
      at: ['2027-01-04T15:00:00Z', '2027-01-03T15:00:00Z', '2027-01-04T13:30:00Z'],
      want: [
        ['Today', 2],
        ['Yesterday', 1],
      ],
    },
  ])('shows each day once: $name', ({ at, want }) => {
    const days = daysOf(
      at.map((a, index) => personLogEntry({ id: 10 - index, at: a })),
      today,
      zone,
    );
    expect(days.map((d) => [d.heading, d.entries.length])).toEqual(want);
    for (const d of days) {
      const times = d.entries.map((entry) => Date.parse(entry.at));
      expect(times).toEqual(times.toSorted((a, b) => b - a));
    }
  });
});
