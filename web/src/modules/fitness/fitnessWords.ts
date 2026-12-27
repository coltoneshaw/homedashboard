import type { FitnessLastWeek, FitnessWorkout } from '@/lib/wire';
import type { WeightUnit } from './fitnessSettings';
import { kindWord } from './kinds';

const SECONDS_IN_MINUTE = 60;
const SECONDS_IN_HOUR = 3600;
const HUNDREDTHS = 100;
const TENTHS = 10;

function twoDigits(value: number): string {
  return String(value).padStart(2, '0');
}

/**
Miles from hundredths of a mile: 320 is "3.20".
*/
export function milesText(hundredthMiles: number): string {
  const whole = Math.floor(hundredthMiles / HUNDREDTHS);
  return `${String(whole)}.${twoDigits(hundredthMiles % HUNDREDTHS)}`;
}

/**
A time from seconds: "28:36", or "1:02:05" past an hour.
*/
export function clockOfSeconds(seconds: number): string {
  const hours = Math.floor(seconds / SECONDS_IN_HOUR);
  const minutes = Math.floor((seconds % SECONDS_IN_HOUR) / SECONDS_IN_MINUTE);
  const rest = seconds % SECONDS_IN_MINUTE;
  return hours > 0
    ? `${String(hours)}:${twoDigits(minutes)}:${twoDigits(rest)}`
    : `${String(minutes)}:${twoDigits(rest)}`;
}

/**
Minutes and seconds a mile: "9:03 /mi". Nothing until both the time and the
distance are above nothing.
*/
export function paceText(seconds: number, hundredthMiles: number): string | undefined {
  if (seconds <= 0 || hundredthMiles <= 0) return undefined;
  return `${clockOfSeconds(Math.round((seconds * HUNDREDTHS) / hundredthMiles))} /mi`;
}

/**
A weight from tenths of the unit, whole when it is whole: 2450 is "245".
*/
export function tenthsText(tenths: number): string {
  const whole = String(Math.floor(tenths / TENTHS)).replaceAll(/\B(?=(\d{3})+$)/g, ',');
  const tenth = tenths % TENTHS;
  return tenth === 0 ? whole : `${whole}.${String(tenth)}`;
}

/**
A score as people say it: "2 of 5".
*/
function scoreText(done: number, planned: number): string {
  return `${String(done)} of ${String(planned)}`;
}

/**
Last week as one line, or nothing when nothing was planned or done.
*/
export function lastWeekText(last: FitnessLastWeek): string | undefined {
  if (last.planned === 0 && last.done === 0) return undefined;
  return last.planned === 0 ? `${String(last.done)} done` : scoreText(last.done, last.planned);
}

/**
What a workout is called on a line: its title, or the kind when it has none.
*/
export function workoutName(workout: FitnessWorkout): string {
  return workout.title === '' ? kindWord(workout.kind) : workout.title;
}

/**
The numbers under a workout's name: a run's distance, time and pace; a
lift's count of lifts and the weight moved. Only what the server sent.
*/
export function workoutDetail(workout: FitnessWorkout, unit: WeightUnit): string {
  const parts: string[] = [];
  if (workout.kind === 'run') {
    if (workout.hundredthMiles !== undefined) parts.push(`${milesText(workout.hundredthMiles)} mi`);
    if (workout.seconds !== undefined) parts.push(clockOfSeconds(workout.seconds));
    if (workout.paceSeconds !== undefined) parts.push(`${clockOfSeconds(workout.paceSeconds)} /mi`);
  } else if (workout.kind === 'other') {
    if (workout.minutes !== undefined) parts.push(`${String(workout.minutes)} min`);
  } else {
    if (workout.liftCount !== undefined) {
      parts.push(workout.liftCount === 1 ? '1 lift' : `${String(workout.liftCount)} lifts`);
    }
    if (workout.tenthsLifted !== undefined && workout.tenthsLifted > 0) {
      parts.push(`${tenthsText(workout.tenthsLifted)} ${unit}`);
    }
  }
  return parts.join(' · ');
}

/**
Plates from hundredths of the unit, as the bar draws them: 4500 is 45, 125 is
1.25.
*/
export function platesOf(hundredths: readonly number[]): number[] {
  return hundredths.map((plate) => plate / HUNDREDTHS);
}

/**
A weight from tenths of the unit, as the bar draws it: 450 is 45.
*/
export function weightOf(tenths: number): number {
  return tenths / TENTHS;
}

/**
The longest run a session takes, in seconds.
*/
export const MAX_RUN_SECONDS = 86_400;

/**
The farthest run a session takes, in hundredths of a mile.
*/
export const MAX_RUN_HUNDREDTHS = 10_000;

/**
Seconds from what a person typed: "37:12", "1:02:05", or whole minutes
("40"). Undefined when it is not a time in range.
*/
export function secondsOfText(text: string): number | undefined {
  const parts = text.trim().split(':');
  if (parts.length > 3 || parts.some((part) => !/^\d+$/.test(part))) return undefined;
  const numbers = parts.map(Number);
  const seconds =
    numbers.length === 1
      ? (numbers[0] ?? 0) * SECONDS_IN_MINUTE
      : numbers.reduce((total, part) => total * SECONDS_IN_MINUTE + part, 0);
  return seconds >= 1 && seconds <= MAX_RUN_SECONDS ? seconds : undefined;
}

/**
Hundredths of a mile from what a person typed: "4.2" is 420. Undefined when
it is not a distance in range.
*/
export function hundredthsOfText(text: string): number | undefined {
  if (!/^\d*(\.\d{0,2})?$/.test(text.trim())) return undefined;
  const hundredths = Math.round(Number(text.trim()) * HUNDREDTHS);
  return hundredths >= 1 && hundredths <= MAX_RUN_HUNDREDTHS ? hundredths : undefined;
}
