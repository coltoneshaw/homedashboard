import type { FormField } from '@/shared/ds';
import { personChoices } from '@/shared/admin';
import type { ChoreJob, ChoreJobInput } from '@/lib/wire';

type Cadence = ChoreJobInput['cadence'];
type DayPart = ChoreJobInput['dayPart'];

/**
A job as the form holds it: every field is a string or a number, and an empty string is "not set".
*/
export interface JobRow {
  id: string;
  title: string;
  note: string;
  cadence: string;
  /**
  Who does it; empty for up for grabs.
  */
  personId: string;
  stars: number;
  dayPart: string;
  /**
  Monday 1 to Sunday 7, for a weekly job; empty for none.
  */
  dueWeekday: string;
  dueOn: string;
}

export const cadences: readonly { value: Cadence; label: string }[] = [
  { value: 'daily', label: 'Every day' },
  { value: 'weekly', label: 'Every week' },
  { value: 'monthly', label: 'Every month' },
  { value: 'once', label: 'Once' },
];
export const dayParts: readonly { value: DayPart; label: string }[] = [
  { value: 'morning', label: 'Morning' },
  { value: 'anytime', label: 'Any time' },
  { value: 'evening', label: 'Evening' },
];
export const weekdays = [
  { value: '', label: 'Any day' },
  { value: '1', label: 'Monday' },
  { value: '2', label: 'Tuesday' },
  { value: '3', label: 'Wednesday' },
  { value: '4', label: 'Thursday' },
  { value: '5', label: 'Friday' },
  { value: '6', label: 'Saturday' },
  { value: '7', label: 'Sunday' },
];

export function labelOf(options: readonly { value: string; label: string }[], value: string) {
  return options.find((option) => option.value === value)?.label ?? value;
}

export function rowOf(job: ChoreJob): JobRow {
  return {
    id: String(job.id),
    title: job.title,
    note: job.note ?? '',
    cadence: job.cadence,
    personId: job.personId === undefined ? '' : String(job.personId),
    stars: job.stars,
    dayPart: job.dayPart,
    dueWeekday: job.dueWeekday === undefined ? '' : String(job.dueWeekday),
    dueOn: job.dueOn ?? '',
  };
}

export function inputOf(row: JobRow): ChoreJobInput {
  const note = row.note.trim();
  return {
    title: row.title.trim(),
    cadence: cadences.find((each) => each.value === row.cadence)?.value ?? 'weekly',
    stars: row.stars,
    dayPart: dayParts.find((each) => each.value === row.dayPart)?.value ?? 'anytime',
    ...(note !== '' && { note }),
    ...(row.personId !== '' && { personId: Number(row.personId) }),
    ...(row.cadence === 'weekly' &&
      row.dueWeekday !== '' && { dueWeekday: Number(row.dueWeekday) }),
    ...(row.cadence === 'once' && row.dueOn !== '' && { dueOn: row.dueOn }),
  };
}

/**
A job with nothing filled in: weekly, any time, up for grabs unless `personId` says whose it is.
*/
export function blankJob(stars: number, personId?: number): JobRow {
  return {
    id: '',
    title: '',
    note: '',
    cadence: 'weekly',
    personId: personId === undefined ? '' : String(personId),
    stars,
    dayPart: 'anytime',
    dueWeekday: '',
    dueOn: '',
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
    { kind: 'select', key: 'personId', label: 'Who', options: personChoices(people, nobody) },
    { kind: 'select', key: 'cadence', label: 'How often', options: cadences },
    { kind: 'select', key: 'dayPart', label: 'When', options: dayParts },
    {
      kind: 'select',
      key: 'dueWeekday',
      label: 'Due on',
      options: weekdays,
      isShown: (draft) => draft.cadence === 'weekly',
    },
    {
      kind: 'date',
      key: 'dueOn',
      label: 'Due on',
      isShown: (draft) => draft.cadence === 'once',
    },
    { kind: 'number', key: 'stars', label: 'Stars', min: 1, max: 10 },
  ];
}
