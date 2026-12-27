import { describe, expect, it } from 'vitest';
import {
  clockOfSeconds,
  lastWeekText,
  milesText,
  paceText,
  tenthsText,
  workoutDetail,
} from './fitnessWords';
import { bareWorkout, fitnessWorkout } from './fitnessFixtures';

describe('fitness words', () => {
  it.each([
    [320, '3.20'],
    [5, '0.05'],
    [1000, '10.00'],
  ])('writes %i hundredths as %s miles', (hundredths, words) => {
    expect(milesText(hundredths)).toBe(words);
  });

  it.each([
    [1716, '28:36'],
    [536, '8:56'],
    [3725, '1:02:05'],
    [0, '0:00'],
  ])('writes %i seconds as %s', (seconds, words) => {
    expect(clockOfSeconds(seconds)).toBe(words);
  });

  it.each([
    [1716, 320, '8:56 /mi'],
    [543, 100, '9:03 /mi'],
    [0, 320, undefined],
    [1716, 0, undefined],
  ])('writes %i seconds over %i hundredths as the pace %s', (seconds, hundredths, words) => {
    expect(paceText(seconds, hundredths)).toBe(words);
  });

  it.each([
    [2450, '245'],
    [2425, '242.5'],
    [102_500, '10,250'],
  ])('writes %i tenths as %s pounds', (tenths, words) => {
    expect(tenthsText(tenths)).toBe(words);
  });

  it.each([
    [{ planned: 5, done: 5 }, '5 of 5'],
    [{ planned: 0, done: 2 }, '2 done'],
    [{ planned: 0, done: 0 }, undefined],
  ])('writes last week %o as %s', (last, words) => {
    expect(lastWeekText(last)).toBe(words);
  });

  it.each([
    ['a run', fitnessWorkout(), '3.20 mi · 28:36 · 8:56 /mi'],
    [
      'a lift',
      fitnessWorkout({
        id: 2,
        personId: 1,
        day: '2026-12-14',
        kind: 'lift' as const,
        title: '',
        liftCount: 1,
        tenthsLifted: 2450,
        note: '',
        isFromStrava: false,
        countsTowardPlan: false,
      }),
      '1 lift · 245 lb',
    ],
    [
      'a run of 3.04 miles',
      fitnessWorkout({ hundredthMiles: 304, seconds: 1651, paceSeconds: 543 }),
      '3.04 mi · 27:31 · 9:03 /mi',
    ],
    [
      'a run with no pace sent',
      bareWorkout({
        id: 3,
        personId: 1,
        day: '2026-12-15',
        kind: 'run' as const,
        title: 'Run',
        hundredthMiles: 100,
        seconds: 600,
        note: '',
        isFromStrava: false,
        countsTowardPlan: false,
      }),
      '1.00 mi · 10:00',
    ],
    [
      'a run with nothing sent',
      bareWorkout({
        id: 4,
        personId: 1,
        day: '2026-12-15',
        kind: 'run' as const,
        title: 'Run',
        note: '',
        isFromStrava: false,
        countsTowardPlan: false,
      }),
      '',
    ],
  ])('writes %s', (_name, workout, words) => {
    expect(workoutDetail(workout, 'lb')).toBe(words);
  });
});

it("writes the weight moved in the household's unit", () => {
  expect(
    workoutDetail(fitnessWorkout({ kind: 'lift', liftCount: 2, tenthsLifted: 62_500 }), 'kg'),
  ).toBe('2 lifts · 6,250 kg');
});
