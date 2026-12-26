import { describe, expect, it } from 'vitest';
import { measureAfter, measureInSteps } from './measureQueue';

describe('measureQueue', () => {
  it.each([
    {
      name: 'step 1 of every job runs before step 2 of any',
      ask: (log: string[]) => {
        measureInSteps(
          () => {
            log.push('a1');
          },
          () => {
            log.push('a2');
          },
        );
        measureInSteps(
          () => {
            log.push('b1');
          },
          () => {
            log.push('b2');
          },
        );
      },
      want: ['a1', 'b1', 'a2', 'b2'],
    },
    {
      name: 'a shorter job just stops',
      ask: (log: string[]) => {
        measureInSteps(
          () => {
            log.push('a1');
          },
          () => {
            log.push('a2');
          },
          () => {
            log.push('a3');
          },
        );
        measureInSteps(() => {
          log.push('b1');
        });
      },
      want: ['a1', 'b1', 'a2', 'a3'],
    },
    {
      name: 'plain jobs run after every step, in the order asked',
      ask: (log: string[]) => {
        measureAfter(() => {
          log.push('p1');
        });
        measureInSteps(
          () => {
            log.push('a1');
          },
          () => {
            log.push('a2');
          },
        );
        measureAfter(() => {
          log.push('p2');
        });
      },
      want: ['a1', 'a2', 'p1', 'p2'],
    },
  ])('$name', async ({ ask, want }) => {
    const log: string[] = [];
    ask(log);
    expect(log).toEqual([]);
    await Promise.resolve();
    expect(log).toEqual(want);
  });
});
