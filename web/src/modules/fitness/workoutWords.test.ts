import { describe, expect, it } from 'vitest';
import { fitnessLift, fitnessSet } from '@/test/wireFixtures';
import { fitnessWorkout, fitnessWorkoutDetail } from './fitnessFixtures';
import { editOf, liftSummary, setWords } from './workoutWords';

describe('workout words', () => {
  it.each([
    [{ reps: 5, tenths: 2450 }, '5 reps at 245 lb'],
    [{ reps: 3, tenths: 2425 }, '3 reps at 242.5 lb'],
    [{ seconds: 60, tenths: 0 }, '60 s, body weight'],
    [{ reps: 0, tenths: 1000 }, '0 reps at 100 lb'],
  ])('writes the set %o as %s', (set, words) => {
    expect(setWords(set, 'lb')).toBe(words);
  });

  it("writes a set in the household's unit", () => {
    expect(setWords(fitnessSet({ reps: 5, tenths: 1000 }), 'kg')).toBe('5 reps at 100 kg');
    const five = fitnessSet({ reps: 5, tenths: 1000 });
    const squat = fitnessLift({ name: 'Squat', sets: [five, five] });
    expect(liftSummary(squat, 'kg')).toBe('2 x 5 at 100 kg');
  });

  it.each([
    [
      'five even sets',
      { name: 'Squat', sets: Array.from({ length: 5 }, () => ({ reps: 5, tenths: 2450 })) },
      '5 x 5 at 245 lb',
    ],
    [
      'timed body weight',
      {
        name: 'Plank',
        sets: [
          { seconds: 60, tenths: 0 },
          { seconds: 60, tenths: 0 },
        ],
      },
      '2 x 60 s, body weight',
    ],
    [
      'a missed set',
      {
        name: 'Squat',
        sets: [
          { reps: 5, tenths: 2450 },
          { reps: 3, tenths: 2450 },
        ],
      },
      undefined,
    ],
    ['no sets', { name: 'Squat', sets: [] }, undefined],
  ])('sums up %s', (_name, lift, words) => {
    expect(liftSummary(lift, 'lb')).toBe(words);
  });

  it.each([
    {
      name: 'a typed run keeps its numbers and takes the new name',
      detail: fitnessWorkoutDetail(),
      draft: { title: ' Easy ', note: 'Fine' },
      sent: {
        day: '2026-12-15',
        title: 'Easy',
        note: 'Fine',
        countsTowardPlan: false,
        hundredthMiles: 320,
        seconds: 1716,
        splits: [540, 520, 560],
      },
    },
    {
      name: 'a Strava run sends its name back as it came',
      detail: fitnessWorkoutDetail({
        workout: fitnessWorkout({ title: 'Morning Run', isFromStrava: true }),
        splits: [],
      }),
      draft: { title: 'Other', note: '' },
      sent: {
        day: '2026-12-15',
        title: 'Morning Run',
        note: '',
        countsTowardPlan: false,
        hundredthMiles: 320,
        seconds: 1716,
      },
    },
    {
      name: 'a session of a regular workout keeps it',
      detail: fitnessWorkoutDetail({ workout: fitnessWorkout({ regularId: 7 }), splits: [] }),
      draft: { title: 'Run', note: '' },
      sent: {
        day: '2026-12-15',
        title: 'Run',
        note: '',
        countsTowardPlan: false,
        hundredthMiles: 320,
        seconds: 1716,
        regularId: 7,
      },
    },
    {
      name: 'another kind keeps its minutes and that it counts toward the plan',
      detail: fitnessWorkoutDetail({
        workout: fitnessWorkout({
          kind: 'other',
          title: 'Yoga',
          minutes: 45,
          countsTowardPlan: true,
          hundredthMiles: undefined,
          seconds: undefined,
          paceSeconds: undefined,
        } as never),
        splits: [],
      }),
      draft: { title: 'Yoga', note: '' },
      sent: { day: '2026-12-15', title: 'Yoga', note: '', minutes: 45, countsTowardPlan: true },
    },
  ])('$name', ({ detail, draft, sent }) => {
    expect(editOf(detail, draft)).toEqual(sent);
  });
});
