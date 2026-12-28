import { monthName } from '@/lib/dates';

/**
The sheet a parent's check-in notice opens.
*/
export const CHECKIN_SHEET = 'money.checkin';

/**
The month under review in words: "November".
*/
export function checkinMonthName(month: string): string {
  return monthName(`${month}-01`);
}

/**
The title of the check-in for a month the server wrote, "Check-in, November", or just "Check-in" before it is known.
*/
export function checkinTitle(month: string | undefined): string {
  const name = month === undefined ? '' : checkinMonthName(month);
  return name === '' ? 'Check-in' : `Check-in, ${name}`;
}

/**
The steps of the walk in the words the server uses, each with its title.
*/
const STEP_TITLES = {
  goals: 'Goals',
  budget: 'Budget',
  savings: 'Savings',
  waiting: 'Waiting',
} as const;

/**
A step of the walk, in the words the server uses.
*/
export type CheckinStep = keyof typeof STEP_TITLES;

/**
Whether a name from the server is a step this screen knows.
*/
export function isCheckinStep(name: string): name is CheckinStep {
  return Object.hasOwn(STEP_TITLES, name);
}

/**
A step's title, or the server's own word for a step this screen does not know.
*/
export function checkinStepTitle(name: string): string {
  return isCheckinStep(name) ? STEP_TITLES[name] : name;
}

/**
Where the walk opens: the first step without a saved note, the last step when all have one, and the first when the month is finished. The server sends notes only, so a step visited without a note counts as not yet visited.
*/
export function checkinOpensAt(checkin: {
  steps: string[];
  notes: { step: string }[];
  finished: boolean;
}): number {
  if (checkin.finished) return 0;
  const open = checkin.steps.findIndex((name) => checkin.notes.every((note) => note.step !== name));
  return open === -1 ? Math.max(checkin.steps.length - 1, 0) : open;
}
