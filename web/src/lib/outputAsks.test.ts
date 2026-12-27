import { describe, expect, it } from 'vitest';
import { outputAsk } from '@/test/wireFixtures';
import { outputAsks } from './outputAsks';
import type { OutputAsk } from './wire';

describe('outputAsks', () => {
  it.each<{ name: string; asks: OutputAsk[]; want: string }>([
    {
      name: 'one ask',
      asks: [outputAsk({ key: 'money.balance' })],
      want: '[{"key":"money.balance"}]',
    },
    {
      name: 'a total for a person in a window',
      asks: [outputAsk({ key: 'chores.done', personId: 2, window: 'week' })],
      want: '[{"key":"chores.done","personId":2,"window":"week"}]',
    },
    {
      name: 'two asks keep their order',
      asks: [outputAsk({ key: 'b.one' }), outputAsk({ key: 'a.two', picked: { which: ['x'] } })],
      want: '[{"key":"b.one"},{"key":"a.two","picked":{"which":["x"]}}]',
    },
  ])('$name', ({ asks, want }) => {
    expect(outputAsks(asks)).toEqual({ ask: want });
  });
});
