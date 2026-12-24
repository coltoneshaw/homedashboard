import type { FormField } from '@/shared/ds';
import type { ChoreJob, ChoreTrip, ChoreTripInput } from '@/lib/wire';

/**
A trip as the form holds it: text only. `who` is a person's id, `everyone` for the whole family, or empty until one is chosen. A job has a key of its own, `job:` and its id, holding the stand-in's id or `excuse`.
*/
export interface TripDraft {
  who: string;
  title: string;
  firstDay: string;
  lastDay: string;
  [job: string]: string;
}

const EXCUSE = 'excuse';
const EVERYONE = 'everyone';

/**
The sentence when Save is pressed with nobody chosen.
*/
export const CHOOSE_WHO = 'Choose who is away.';
const jobKey = (id: number) => `job:${String(id)}`;

interface Face {
  id: number;
  name: string;
  color: string;
}

/**
The jobs the trip decides about: the traveler's own, in the server's order. The family's trip has none.
*/
function travelerJobs(jobs: readonly ChoreJob[], who: string): readonly ChoreJob[] {
  return who === '' || who === EVERYONE ? [] : jobs.filter((job) => job.personId === Number(who));
}

/**
A trip with nobody chosen yet, starting today for one day. A family trip excuses every job in the house, so it is never the default.
*/
export function blankTrip(today: string): TripDraft {
  return { who: '', title: '', firstDay: today, lastDay: today };
}

/**
An existing trip as the form holds it. A job the trip does not name is excused, as the trip would treat it.
*/
export function draftOf(trip: ChoreTrip): TripDraft {
  const draft: TripDraft = {
    who: trip.personId === undefined ? EVERYONE : String(trip.personId),
    title: trip.title ?? '',
    firstDay: trip.firstDay,
    lastDay: trip.lastDay,
  };
  for (const job of trip.jobs) {
    draft[jobKey(job.jobId)] = job.standInId === undefined ? EXCUSE : String(job.standInId);
  }
  return draft;
}

/**
What goes to the server: the traveler's jobs each handed over or excused. A job with no answer is excused.
*/
export function inputOf(draft: TripDraft, jobs: readonly ChoreJob[]): ChoreTripInput {
  const who = draft.who;
  const title = draft.title.trim();
  return {
    firstDay: draft.firstDay,
    lastDay: draft.lastDay,
    ...(who !== '' && who !== EVERYONE && { personId: Number(who) }),
    ...(title !== '' && { title }),
    jobs: travelerJobs(jobs, who).map((job) => {
      const standIn = draft[jobKey(job.id)] ?? EXCUSE;
      return standIn === EXCUSE ? { jobId: job.id } : { jobId: job.id, standInId: Number(standIn) };
    }),
  };
}

/**
The fields of the trip form: who is away, the days, where, and for each of their jobs who does it.
*/
export function tripFields(
  people: readonly Face[],
  jobs: readonly ChoreJob[],
  draft: TripDraft,
): readonly FormField<TripDraft>[] {
  const who = draft.who;
  const standIns = people.filter((person) => String(person.id) !== who);
  return [
    {
      kind: 'select',
      key: 'who',
      label: 'Who is away',
      options: [
        { value: '', label: 'Choose' },
        { value: EVERYONE, label: 'Everyone' },
        ...people.map((person) => ({ value: String(person.id), label: person.name })),
      ],
    },
    { kind: 'date', key: 'firstDay', label: 'From', isRequired: true, isPaired: true },
    { kind: 'date', key: 'lastDay', label: 'To', isRequired: true, isPaired: true },
    { kind: 'text', key: 'title', label: 'Where' },
    ...travelerJobs(jobs, who).map((job): FormField<TripDraft> => ({
      kind: 'select',
      key: jobKey(job.id),
      label: job.title,
      options: [
        { value: EXCUSE, label: 'Excuse' },
        ...standIns.map((person) => ({ value: String(person.id), label: person.name })),
      ],
    })),
  ];
}

/**
Gives every job of the traveler an answer, excused unless one is there, so the form shows what is sent.
*/
export function withJobs(draft: TripDraft, jobs: readonly ChoreJob[]): TripDraft {
  const filled = { ...draft };
  const theirs = travelerJobs(jobs, draft.who);
  for (const job of theirs) {
    filled[jobKey(job.id)] ??= EXCUSE;
  }
  return filled;
}
