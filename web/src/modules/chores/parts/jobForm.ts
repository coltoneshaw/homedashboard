import type { FormField } from '@/shared/ds';
import { personChoices } from '@/shared/admin';
import type { Day } from '@/lib/dates';
import type { ChoreJob, ChoreJobInput, Repeat } from '@/lib/wire';

type DayPart = ChoreJobInput['dayPart'];

/**
A job as the form holds it: every field is a string or a number, and an empty string is "not set".
*/
export interface JobRow {
  id: string;
  title: string;
  note: string;
  /**
  Who does it; empty for up for grabs.
  */
  personId: string;
  stars: number;
  dayPart: string;
  /**
  The first day, which every "every 2 weeks" counts from; a one-off's own day.
  */
  startsOn: Day;
  /**
  How often it comes round; null for once.
  */
  repeat: Repeat | null;
  /**
  The server's words for how often, shown as sent; empty for a job not yet saved.
  */
  repeatLabel: string;
}

export const dayParts: readonly { value: DayPart; label: string }[] = [
  { value: 'morning', label: 'Morning' },
  { value: 'anytime', label: 'Any time' },
  { value: 'evening', label: 'Evening' },
];

export function labelOf(options: readonly { value: string; label: string }[], value: string) {
  return options.find((option) => option.value === value)?.label ?? value;
}

/**
The form's copy of a saved job. `today` starts a job that has no first day.
*/
export function rowOf(job: ChoreJob, today: Day): JobRow {
  return {
    id: String(job.id),
    title: job.title,
    note: job.note ?? '',
    personId: job.personId === undefined ? '' : String(job.personId),
    stars: job.stars,
    dayPart: job.dayPart,
    startsOn: job.startsOn ?? job.dueOn ?? today,
    repeat: job.repeat ?? null,
    repeatLabel: job.repeatLabel,
  };
}

export function inputOf(row: JobRow): ChoreJobInput {
  const note = row.note.trim();
  return {
    title: row.title.trim(),
    stars: row.stars,
    dayPart: dayParts.find((each) => each.value === row.dayPart)?.value ?? 'anytime',
    ...(note !== '' && { note }),
    ...(row.repeat === null
      ? { dueOn: row.startsOn }
      : {
          repeat: row.repeat,
          startsOn: row.startsOn,
          ...(row.personId !== '' && { personId: Number(row.personId) }),
        }),
  };
}

/**
A job with nothing filled in: every week from `today`, any time, up for grabs unless `personId` says whose it is.
*/
export function blankJob(stars: number, today: Day, personId?: number): JobRow {
  return {
    id: '',
    title: '',
    note: '',
    personId: personId === undefined ? '' : String(personId),
    stars,
    dayPart: 'anytime',
    startsOn: today,
    repeat: { every: 'week', interval: 1 },
    repeatLabel: '',
  };
}

/**
The fields of the job form, the same in Admin and in the dialog on a tile. `nobody` is what the empty Who is called.
*/
export function jobFields(
  people: readonly { id: string; name: string; color: string }[],
  nobody: string,
): readonly FormField<JobRow>[] {
  return [
    { kind: 'text', key: 'title', label: 'Job', isRequired: true },
    { kind: 'textarea', key: 'note', label: 'Note' },
    {
      kind: 'select',
      key: 'personId',
      label: 'Who',
      options: personChoices(people, nobody),
      // A one-off is up for grabs.
      isShown: (draft) => draft.repeat !== null,
    },
    { kind: 'date', key: 'startsOn', label: 'Starts', isRequired: true },
    {
      kind: 'repeat',
      key: 'repeat',
      label: 'How often',
      start: (draft) => draft.startsOn,
      isAnyDay: true,
    },
    { kind: 'select', key: 'dayPart', label: 'When', options: dayParts },
    { kind: 'number', key: 'stars', label: 'Stars', min: 1, max: 10 },
  ];
}
