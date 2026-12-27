import { describe, expect, it } from 'vitest';
import type { FitnessNextLift } from '@/lib/wire';
import { fitnessNextLift } from '@/test/wireFixtures';
import { fitnessPerson } from './fitnessFixtures';
import {
  heardWeight,
  nextSessions,
  setsText,
  stepText,
  weightText,
  whenText,
} from './nextSessions';

const lift = (overrides: Partial<FitnessNextLift> = {}): FitnessNextLift =>
  fitnessNextLift({
    exercise: 'Squat',
    sets: 5,
    reps: 5,
    tenths: 2500,
    stepTenths: 50,
    lastTenths: 2450,
    isAsPlanned: true,
    warmups: 0,
    ...overrides,
  });

describe('next sessions', () => {
  it.each([
    {
      name: "today's lift first, then the rest of the week",
      person: fitnessPerson(),
      count: 3,
      sessions: [
        { day: '2026-12-16', kind: 'lift' },
        { day: '2026-12-17', kind: 'run' },
        { day: '2026-12-19', kind: 'run' },
      ],
    },
    {
      name: 'into next week once this one runs out',
      person: fitnessPerson(),
      count: 5,
      sessions: [
        { day: '2026-12-16', kind: 'lift' },
        { day: '2026-12-17', kind: 'run' },
        { day: '2026-12-19', kind: 'run' },
        { day: '2026-12-21', kind: 'lift' },
        { day: '2026-12-22', kind: 'run' },
      ],
    },
    {
      name: 'nothing for a person with no plan',
      person: fitnessPerson({
        plan: [],
        days: fitnessPerson().days.map((day) => ({ ...day, planned: [] })),
      }),
      count: 2,
      sessions: [],
    },
  ])('$name', ({ person, count, sessions }) => {
    expect(nextSessions(person, count)).toEqual(sessions);
  });

  it('skips a session already done today', () => {
    const person = fitnessPerson();
    const days = person.days.map((day) =>
      day.isToday
        ? {
            ...day,
            workouts: [{ ...(person.days[0]?.workouts[0] ?? ({} as never)), day: day.day }],
          }
        : day,
    );
    expect(nextSessions({ ...person, days }, 1)).toEqual([{ day: '2026-12-17', kind: 'run' }]);
  });

  it.each([
    ['2026-12-16', 'Today'],
    ['2026-12-17', 'Tomorrow'],
    ['2026-12-19', 'Sat'],
    ['2026-12-21', 'Mon, Dec 21'],
  ])('says %s as %s from Wednesday', (day, words) => {
    expect(whenText(day, '2026-12-16')).toBe(words);
  });

  it.each([
    { name: 'reps', lift: lift(), sets: '5 x 5', step: '+5' },
    {
      name: 'a timed move',
      lift: lift({ reps: undefined, seconds: 60 } as never),
      sets: '5 x 60 s',
      step: '+5',
    },
    { name: 'the same weight again', lift: lift({ tenths: 2450 }), sets: '5 x 5', step: '' },
    {
      name: "the server's step, not the difference",
      lift: lift({ tenths: 2550, stepTenths: 100 }),
      sets: '5 x 5',
      step: '+10',
    },
    {
      name: 'never done',
      lift: lift({ lastTenths: undefined } as never),
      sets: '5 x 5',
      step: '',
    },
  ])('writes $name', ({ lift: one, sets, step }) => {
    expect(setsText(one)).toBe(sets);
    expect(stepText(one)).toBe(step);
  });

  it.each([
    [0, 'Body'],
    [2425, '242.5'],
  ])('writes the weight %i as %s', (tenths, words) => {
    expect(weightText(tenths)).toBe(words);
  });

  it.each([
    { which: 'last' as const, tenths: 2450, unit: 'lb' as const, heard: 'last 245 pounds' },
    { which: 'next' as const, tenths: 1000, unit: 'kg' as const, heard: 'next 100 kilograms' },
    { which: 'next' as const, tenths: 0, unit: 'lb' as const, heard: 'next body weight' },
    { which: 'last' as const, tenths: undefined, unit: 'lb' as const, heard: 'last: new' },
  ])('says $heard', ({ which, tenths, unit, heard }) => {
    expect(heardWeight(which, tenths, unit)).toBe(heard);
  });
});
