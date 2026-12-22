import type { ChoreItem, ChorePerson } from '@/lib/wire';
import { weekdayName } from '@/lib/dates';

/**
A person's jobs in the order a tile draws them: what is for today (every daily job, and anything due today or late), then the rest of the week and month.
*/
export function splitJobs(person: ChorePerson): { today: ChoreItem[]; later: ChoreItem[] } {
  const isToday = (job: ChoreItem) =>
    job.cadence === 'daily' || job.due === 'today' || job.due === 'late';
  return {
    today: person.jobs.filter((job) => isToday(job)),
    later: person.jobs.filter((job) => !isToday(job)),
  };
}

/**
The words under a weekly or monthly job: when it counts for and, once done, the day it was.
*/
export function periodWords(job: ChoreItem): string {
  const period = job.cadence === 'monthly' ? 'This month' : 'This week';
  if (job.isDone && job.doneOn) return `${period}, done ${weekdayName(job.doneOn)}`;
  return job.cadence === 'monthly' ? `${period}, any day` : period;
}

/**
Who is directly above a person in the race: the one with the fewest stars among those with more. Nothing when the person leads or the race is hidden.
*/
export function above(
  people: readonly ChorePerson[],
  personId: number,
): { personId: number; behind: number } | undefined {
  const mine = people.find((person) => person.personId === personId)?.starsThisWeek;
  if (mine === undefined) return undefined;
  let found: { personId: number; behind: number } | undefined;
  for (const person of people) {
    const stars = person.starsThisWeek;
    if (stars === undefined || stars <= mine) continue;
    if (found === undefined || stars - mine < found.behind) {
      found = { personId: person.personId, behind: stars - mine };
    }
  }
  return found;
}
