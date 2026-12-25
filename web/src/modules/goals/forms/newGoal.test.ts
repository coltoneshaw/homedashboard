import { describe, expect, it } from 'vitest';
import { goalType, goalUnit } from '@/test/wireFixtures';
import { blankNewGoal, milliOf, newGoalBody, newGoalFields } from './newGoal';

describe('milliOf', () => {
  // Typed words in, milli-units out; never the other way, since the form shows
  // no milli-units and the edit form has no target. Places past a thousandth
  // are rounded to the nearest thousandth without a word.
  it.each([
    { typed: '0.1', milli: 100 },
    { typed: '2.5', milli: 2500 },
    { typed: '10', milli: 10_000 },
    { typed: '165', milli: 165_000 },
    { typed: '1.005', milli: 1005 },
    { typed: '1.0004', milli: 1000 },
    { typed: '1.0005', milli: 1001 },
  ])('$typed is $milli', ({ typed, milli }) => {
    expect(milliOf(typed)).toBe(milli);
  });
});

describe('newGoalBody', () => {
  it.each([
    { typed: '10', milli: 10_000 },
    { typed: '2.5', milli: 2500 },
    { typed: '1.0004', milli: 1000 },
  ])('sends a target of $typed as $milli', ({ typed, milli }) => {
    const body = newGoalBody(
      { ...blankNewGoal, kind: 'count', frame: 'open', pace: 'whole', target: typed },
      [goalType({ unit: goalUnit({ label: '' }) })],
    );
    expect(body).toEqual({ frame: 'open', rhythm: 'whole', targetMilli: milli });
  });
});

describe('newGoalFields', () => {
  const types = [
    goalType({ key: 'miles', shape: 'level', unit: goalUnit({ label: 'miles' }) }),
    goalType({ key: 'money', shape: 'level', unit: goalUnit({ kind: 'money', label: '$' }) }),
    goalType({ key: 'free', shape: 'level', unit: goalUnit({ label: '' }) }),
  ];
  // The names of the number fields a person is asked for a new goal of a kind.
  const askedFor = (kind: string) => {
    const draft = { ...blankNewGoal, isNew: true, kind, frame: 'open', pace: 'whole' };
    return newGoalFields(types)
      .filter((field) => field.isShown?.(draft) ?? true)
      .filter((field) => field.key === 'target' || field.key === 'start')
      .map((field) => field.label);
  };

  it.each([
    { kind: 'miles', asked: ['Target (miles)', 'Starts at (miles)'] },
    { kind: 'money', asked: ['Target ($)', 'Starts at ($)'] },
    { kind: 'free', asked: ['Target', 'Starts at'] },
  ])('names the number fields of $kind with its unit', ({ kind, asked }) => {
    expect(askedFor(kind)).toEqual(asked);
  });
});
