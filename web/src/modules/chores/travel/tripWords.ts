import { addDays, daysBetween } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { ChoreTrip } from '@/lib/wire';

/**
The trips that are on or after today, earliest first, and the ones that are over, latest first.
*/
export function splitTrips(trips: readonly ChoreTrip[], today: Day) {
  const byStart = trips.toSorted((a, b) => a.firstDay.localeCompare(b.firstDay));
  return {
    coming: byStart.filter((trip) => trip.lastDay >= today),
    past: byStart.filter((trip) => trip.lastDay < today).toReversed(),
  };
}

/**
How far off a trip is: "Now" while it is on, "Tomorrow", "In 6 days".
*/
export function whenWords(trip: ChoreTrip, today: Day): string {
  if (trip.firstDay <= today) return 'Now';
  const days = daysBetween(today, trip.firstDay);
  return days === 1 ? 'Tomorrow' : `In ${String(days)} days`;
}

/**
What a trip does to jobs: "All jobs excused", "2 handed over, 1 excused", "No jobs".
*/
export function jobsWords(trip: ChoreTrip): string {
  if (trip.personId === undefined) return 'All jobs excused';
  const handed = trip.jobs.filter((job) => job.standInId !== undefined).length;
  const excused = trip.jobs.length - handed;
  const parts = [
    ...(handed > 0 ? [`${String(handed)} handed over`] : []),
    ...(excused > 0 ? [`${String(excused)} excused`] : []),
  ];
  return parts.length === 0 ? 'No jobs' : parts.join(', ');
}

/**
The days a trip lies in a year, both ends counted.
*/
export function daysInYear(trip: ChoreTrip, year: string): number {
  const first = trip.firstDay < `${year}-01-01` ? `${year}-01-01` : trip.firstDay;
  const last = trip.lastDay > `${year}-12-31` ? `${year}-12-31` : trip.lastDay;
  return first > last ? 0 : daysBetween(first, addDays(last, 1));
}

/**
Days away this year for each traveler, most first. A trip for the family counts for none of them.
*/
export function awayThisYear(trips: readonly ChoreTrip[], year: string) {
  const totals = new Map<number, number>();
  for (const trip of trips) {
    if (trip.personId === undefined) continue;
    totals.set(trip.personId, (totals.get(trip.personId) ?? 0) + daysInYear(trip, year));
  }
  return [...totals]
    .filter(([, days]) => days > 0)
    .map(([personId, days]) => ({ personId, days }))
    .toSorted((a, b) => b.days - a.days);
}
