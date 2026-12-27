import { describe, expect, it } from 'vitest';
import type { FitnessSessionSet } from '@/lib/wire';
import { fitnessSessionLift, fitnessSessionSet } from './fitnessFixtures';
import { nextText, roundText, setLabel, setsOf, tapped } from './sessionWords';

const work = setsOf(fitnessSessionLift(), 'workout');
const warmup = setsOf(fitnessSessionLift(), 'warmup');

/**
A held set: 45 seconds with no reps.
*/
function timed(isDone = false): FitnessSessionSet {
  return fitnessSessionSet({ n: 1, seconds: 45, tenths: 2400, done: isDone, isWarmup: false });
}

describe('tapped', () => {
  it.each([
    ['not done is done as planned', fitnessSessionSet(), { reps: 5, done: true }],
    ['done gives a rep back', fitnessSessionSet({ done: true, reps: 3 }), { reps: 2, done: true }],
    [
      'done at one rep is not done again, planned reps back',
      fitnessSessionSet({ done: true, reps: 1 }),
      { reps: 5, done: false },
    ],
    ['a timed set is done', timed(), { seconds: 45, done: true }],
    ['a timed set done is not done', timed(true), { seconds: 45, done: false }],
  ])('%s', (_, set, want) => {
    expect(tapped(set, work)).toEqual({ tenths: 2400, isWarmup: false, ...want });
  });
});

describe('words', () => {
  it.each([
    ['the work sets', roundText(work), '5 × 5'],
    ['the warmup', roundText(warmup), '1 × 5'],
    ['timed sets', roundText([timed()]), '1 × 0:45'],
    ['the next weight', nextText(work, 'lb'), 'Next 240 lb'],
    ['all done', nextText([fitnessSessionSet({ done: true })], 'lb'), 'Done at 240 lb'],
    [
      'a set for a screen reader',
      setLabel(fitnessSessionSet({ done: true, reps: 4 }), 2, 'lb'),
      'Set 2, 4 reps at 240 lb, done',
    ],
  ])('%s', (_, got, want) => {
    expect(got).toBe(want);
  });

  it('says nothing of the weight for bodyweight', () => {
    expect(nextText([fitnessSessionSet({ tenths: 0 })], 'lb')).toBeUndefined();
  });
});
