import { describe, expect, it } from 'vitest';
import type { ChoreTrip } from '@/lib/wire';
import { choreTrip, choreTripJob, without } from '@/test/wireFixtures';
import { awayThisYear, daysInYear, jobsWords, splitTrips, whenWords } from './tripWords';

/**
Job 3, which its owner is excused from on a trip: no stand-in.
*/
const excused = without(choreTripJob({ jobId: 3 }), 'standInId');

function familyTrip(overrides: Partial<ChoreTrip>): ChoreTrip {
  const trip = choreTrip(overrides);
  delete trip.personId;
  return trip;
}

const today = '2026-12-14';

describe('splitTrips', () => {
  it('puts trips still to come or on first, earliest first, and the over ones last-first', () => {
    const now = choreTrip({ id: 1, firstDay: '2026-12-12', lastDay: '2026-12-15' });
    const later = choreTrip({ id: 2, firstDay: '2027-01-09', lastDay: '2027-01-12' });
    const old = choreTrip({ id: 3, firstDay: '2026-10-14', lastDay: '2026-10-16' });
    const older = choreTrip({ id: 4, firstDay: '2026-08-01', lastDay: '2026-08-03' });
    const { coming, past } = splitTrips([later, older, now, old], today);
    expect(coming.map((trip) => trip.id)).toEqual([1, 2]);
    expect(past.map((trip) => trip.id)).toEqual([3, 4]);
  });
});

describe('whenWords', () => {
  it.each([
    ['2026-12-12', 'Now'],
    ['2026-12-14', 'Now'],
    ['2026-12-15', 'Tomorrow'],
    ['2026-12-20', 'In 6 days'],
  ])('a trip from %s reads %s', (firstDay, words) => {
    expect(whenWords(choreTrip({ firstDay, lastDay: '2027-01-31' }), today)).toBe(words);
  });
});

describe('jobsWords', () => {
  it.each([
    [choreTrip({ personId: 1, jobs: [] }), 'No jobs'],
    [familyTrip({ jobs: [] }), 'All jobs excused'],
    [
      choreTrip({
        personId: 1,
        jobs: [
          choreTripJob({ jobId: 1, standInId: 2 }),
          choreTripJob({ jobId: 2, standInId: 3 }),
          excused,
        ],
      }),
      '2 handed over, 1 excused',
    ],
    [choreTrip({ personId: 1, jobs: [excused] }), '1 excused'],
  ])('%j reads %s', (trip, words) => {
    expect(jobsWords(trip)).toBe(words);
  });
});

describe('daysInYear', () => {
  it.each([
    ['2026-12-28', '2026-12-31', '2026', 4],
    ['2026-12-30', '2027-01-02', '2026', 2],
    ['2026-12-30', '2027-01-02', '2027', 2],
    ['2026-12-30', '2027-01-02', '2028', 0],
  ])('%s to %s in %s is %i days', (firstDay, lastDay, year, days) => {
    expect(daysInYear(choreTrip({ firstDay, lastDay }), year)).toBe(days);
  });
});

describe('awayThisYear', () => {
  it('adds each traveler up, most first, and leaves the family trips out', () => {
    const trips = [
      choreTrip({ id: 1, personId: 1, firstDay: '2026-12-28', lastDay: '2026-12-31' }),
      choreTrip({ id: 2, personId: 2, firstDay: '2026-01-09', lastDay: '2026-01-12' }),
      choreTrip({ id: 3, personId: 2, firstDay: '2026-02-01', lastDay: '2026-02-03' }),
      familyTrip({ id: 4, firstDay: '2026-02-13', lastDay: '2026-02-15' }),
    ];
    expect(awayThisYear(trips, '2026')).toEqual([
      { personId: 2, days: 7 },
      { personId: 1, days: 4 },
    ]);
  });
});
