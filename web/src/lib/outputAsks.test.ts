import { describe, expect, it } from 'vitest';
import { outputAsks } from './outputAsks';
import type { OutputAsk } from './wire';

describe('outputAsks', () => {
  it.each<{ name: string; asks: OutputAsk[]; want: string }>([
    { name: 'one ask', asks: [{ key: 'money.balance' }], want: '[{"key":"money.balance"}]' },
    {
      name: 'a total for a person in a window',
      asks: [{ key: 'chores.done', personId: 2, window: 'week' }],
      want: '[{"key":"chores.done","personId":2,"window":"week"}]',
    },
    {
      name: 'two asks keep their order',
      asks: [{ key: 'b.one' }, { key: 'a.two', picked: { which: ['x'] } }],
      want: '[{"key":"b.one"},{"key":"a.two","picked":{"which":["x"]}}]',
    },
  ])('$name', ({ asks, want }) => {
    expect(outputAsks(asks)).toEqual({ ask: want });
  });
});
