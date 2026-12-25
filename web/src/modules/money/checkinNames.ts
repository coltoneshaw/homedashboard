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
The steps of the walk, in the words the server uses.
*/
export type CheckinStep = 'goals' | 'budget' | 'savings' | 'waiting';

/**
Whether a name from the server is a step this screen knows.
*/
export function isCheckinStep(name: string): name is CheckinStep {
  return ['goals', 'budget', 'savings', 'waiting'].includes(name);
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
