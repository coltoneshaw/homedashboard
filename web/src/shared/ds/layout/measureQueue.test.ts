import { describe, expect, it } from 'vitest';
import { measureAfter, measureInSteps, readOnce } from './measureQueue';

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
          return undefined;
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
          return undefined;
        });
      },
      want: ['a1', 'a2', 'p1', 'p2'],
    },
    {
      name: 'plain jobs all read before any writes what it returned',
      ask: (log: string[]) => {
        measureAfter(() => {
          log.push('read 1');
          return () => {
            log.push('write 1');
          };
        });
        measureAfter(() => {
          log.push('read 2');
          return () => {
            log.push('write 2');
          };
        });
      },
      want: ['read 1', 'read 2', 'write 1', 'write 2'],
    },
    {
      name: 'a read asked twice in one step is read once, and again in the next',
      ask: (log: string[]) => {
        const key = {};
        const look = (who: string) => () => {
          log.push(`${who} ${readOnce(key, () => (log.push('looked'), 'seen'))}`);
        };
        measureInSteps(look('a1'), look('a2'));
        measureInSteps(look('b1'), look('b2'));
      },
      want: ['looked', 'a1 seen', 'b1 seen', 'looked', 'a2 seen', 'b2 seen'],
    },
  ])('$name', async ({ ask, want }) => {
    const log: string[] = [];
    ask(log);
    expect(log).toEqual([]);
    await Promise.resolve();
    expect(log).toEqual(want);
  });
  it('reads every time outside a flush', () => {
    const key = {};
    let looks = 0;
    readOnce(key, () => (looks += 1));
    readOnce(key, () => (looks += 1));
    expect(looks).toBe(2);
  });
});
