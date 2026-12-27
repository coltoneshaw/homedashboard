import type { QueryState } from '@tanstack/react-query';
import { describe, expect, it } from 'vitest';
import type { Board, ShownState } from '@/lib/wire';
import { board, boardItem, shownState } from '@/test/wireFixtures';
import { askAgain } from './useSavedBoard';

const asking = { ask: { key: 'chores.jobs_done' }, test: 'any', whileOff: 'closeUp' } as const;

/**
A board's query as it stands after an answer sent at `at`: one tile with no
number, and one that shows only when with `shown`, unless `isPlain`.
*/
function answered(at: number, shown: ShownState | undefined, isPlain = false): QueryState<Board> {
  return {
    data: board({
      items: [
        boardItem({ id: 'day', widget: 'day', size: '1x1' }),
        boardItem({
          id: 'jobs',
          widget: 'jobs',
          size: '1x1',
          ...(!isPlain && { showWhen: asking }),
          ...(shown && { shown }),
        }),
      ],
    }),
    dataUpdateCount: 1,
    dataUpdatedAt: at,
    error: null,
    errorUpdateCount: 0,
    errorUpdatedAt: 0,
    fetchFailureCount: 0,
    fetchFailureReason: null,
    fetchMeta: null,
    isInvalidated: false,
    status: 'success',
    fetchStatus: 'idle',
  };
}

const clear: ShownState = shownState({ state: 'shown' });
const hidden: ShownState = shownState({ state: 'hidden' });
const unknown: ShownState = shownState({ state: 'unknown', reason: 'slow' });

describe('askAgain', () => {
  it.each([
    { name: 'no showWhen tile', steps: [{ shown: undefined, isPlain: true, want: false }] },
    { name: 'all clear', steps: [{ shown: clear, want: 300_000 }] },
    { name: 'a hidden answer is clear', steps: [{ shown: hidden, want: 300_000 }] },
    { name: 'first unknown', steps: [{ shown: unknown, want: 5000 }] },
    {
      name: 'still unknown on the next answer',
      steps: [
        { shown: unknown, want: 5000 },
        { shown: unknown, want: 300_000 },
      ],
    },
    {
      name: 'clear again, then unknown again',
      steps: [
        { shown: unknown, want: 5000 },
        { shown: unknown, want: 300_000 },
        { shown: clear, want: 300_000 },
        { shown: unknown, want: 5000 },
      ],
    },
  ])('$name', ({ name, steps }) => {
    // The first unknown answer is kept per board, so each row is its own board.
    const results = steps.map((step, index) =>
      askAgain(name, answered(1000 * (index + 1), step.shown, 'isPlain' in step)),
    );
    expect(results).toEqual(steps.map(({ want }) => want));
  });
});
