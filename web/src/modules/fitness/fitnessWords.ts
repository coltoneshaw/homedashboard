import type { FitnessLastWeek, FitnessWorkout } from '@/lib/wire';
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
Pounds from tenths of a pound, whole when they are whole: 2450 is "245".
*/
export function poundsText(tenthPounds: number): string {
  const whole = String(Math.floor(tenthPounds / TENTHS)).replaceAll(/\B(?=(\d{3})+$)/g, ',');
  const tenth = tenthPounds % TENTHS;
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
export function workoutDetail(workout: FitnessWorkout): string {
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
    if (workout.tenthPoundsLifted !== undefined && workout.tenthPoundsLifted > 0) {
      parts.push(`${poundsText(workout.tenthPoundsLifted)} lb`);
    }
  }
  return parts.join(' · ');
}
