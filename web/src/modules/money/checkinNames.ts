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
