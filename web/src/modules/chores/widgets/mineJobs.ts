import type { ChoreItem, ChorePerson } from '@/lib/wire';
import { weekdayName } from '@/lib/dates';

/**
A person's jobs in the order a tile draws them: what is for today (every daily job, and anything due today or late), then the rest of the week and month.
*/
export function splitJobs(person: ChorePerson): { today: ChoreItem[]; later: ChoreItem[] } {
  const isToday = (job: ChoreItem) => job.isEveryDay || job.due === 'today' || job.due === 'late';
  return {
    today: person.jobs.filter((job) => isToday(job)),
    later: person.jobs.filter((job) => !isToday(job)),
  };
}

/**
The words under a job that counts for a stretch: the server's words and, once
done, the day it was.
*/
export function periodWords(job: ChoreItem): string {
  return job.isDone && job.doneOn
    ? `${job.stretchName}, done ${weekdayName(job.doneOn)}`
    : job.stretchLabel;
}
