import { describe, expect, it } from 'vitest';
import type { ShowWhen } from '@/lib/wire';
import { outputAsk } from '@/test/wireFixtures';
import { askOf, draftOf, isAmountTest, showWhenOf } from './showWhenDraft';
import type { ShowWhenDraft } from './showWhenDraft';

const off = { whileOff: 'closeUp' } as const satisfies Pick<ShowWhen, 'whileOff'>;

describe('draftOf', () => {
  it.each<{ name: string; showWhen: ShowWhen | undefined; draft: ShowWhenDraft }>([
    { name: 'nothing saved', showWhen: undefined, draft: { key: '', test: 'any' } },
    {
      name: 'a number for someone over a span',
      showWhen: {
        ask: outputAsk({ key: 'chores.done', personId: 2, window: 'week' }),
        test: 'over',
        valueMilli: 2500,
        ...off,
      },
      draft: { key: 'chores.done', personId: 2, window: 'week', test: 'over', value: 2.5 },
    },
    {
      name: "the household's number with no amount",
      showWhen: { ask: outputAsk({ key: 'money.flow' }), test: 'attention', ...off },
      draft: { key: 'money.flow', test: 'attention' },
    },
  ])('opens $name', ({ showWhen, draft }) => {
    expect(draftOf(showWhen)).toEqual(draft);
  });
});

describe('isAmountTest', () => {
  it.each<{ test: ShowWhen['test']; isAmount: boolean }>([
    { test: 'over', isAmount: true },
    { test: 'under', isAmount: true },
    { test: 'attention', isAmount: false },
    { test: 'any', isAmount: false },
  ])('$test needs an amount: $isAmount', ({ test, isAmount }) => {
    expect(isAmountTest(test)).toBe(isAmount);
  });
});

describe('askOf', () => {
  it.each<{ name: string; draft: ShowWhenDraft; ask: ReturnType<typeof askOf> }>([
    { name: 'a bare number', draft: { key: 'a.b', test: 'any' }, ask: outputAsk({ key: 'a.b' }) },
    {
      name: 'whose and when',
      draft: { key: 'a.b', personId: 3, window: 'month', test: 'over', value: 1 },
      ask: outputAsk({ key: 'a.b', personId: 3, window: 'month' }),
    },
  ])('asks for $name', ({ draft, ask }) => {
    expect(askOf(draft)).toEqual(ask);
  });
});

describe('showWhenOf', () => {
  it.each<{ name: string; draft: ShowWhenDraft; saved: ShowWhen | undefined }>([
    { name: 'nothing when no number is picked', draft: { key: '', test: 'any' }, saved: undefined },
    {
      name: 'nothing when an amount is missing',
      draft: { key: 'a.b', test: 'under' },
      saved: undefined,
    },
    {
      name: 'the amount in thousandths, rounded',
      draft: { key: 'a.b', personId: 1, window: 'today', test: 'under', value: 1.2345 },
      saved: {
        ask: outputAsk({ key: 'a.b', personId: 1, window: 'today' }),
        test: 'under',
        valueMilli: 1235,
        ...off,
      },
    },
    {
      name: 'no amount for a test that takes none',
      draft: { key: 'a.b', test: 'any', value: 4 },
      saved: { ask: outputAsk({ key: 'a.b' }), test: 'any', ...off },
    },
  ])('saves $name', ({ draft, saved }) => {
    expect(showWhenOf(draft, off)).toEqual(saved);
  });

  it.each<{ name: string; draft: ShowWhenDraft }>([
    {
      name: 'with no amount',
      draft: { key: 'a.b', personId: 2, window: 'week', test: 'attention' },
    },
    { name: 'with an amount', draft: { key: 'a.b', test: 'over', value: 7 } },
  ])('opens again as it was saved, $name', ({ draft }) => {
    expect(draftOf(showWhenOf(draft, off))).toEqual(draft);
  });
});
