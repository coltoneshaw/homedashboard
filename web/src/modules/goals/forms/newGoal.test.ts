import { describe, expect, it } from 'vitest';
import { goalType, goalUnit } from '@/test/wireFixtures';
import { blankNewGoal, milliOf, newGoalBody } from './newGoal';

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
