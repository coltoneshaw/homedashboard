import { describe, expect, it } from 'vitest';
import { moneyCategory } from '@/test/wireFixtures';
import { limitsSentence, wentSentence } from './budgetFacts';

const limit = (name: string, percent: number) => moneyCategory({ name, percent, kind: 'limit' });

describe('limitsSentence', () => {
  it.each([
    [
      'one over, two on track',
      [limit('Eating out', 112), limit('Fuel', 40), limit('Fun', 20)],
      'Eating out is over its limit. The other two are on track.',
    ],
    [
      'one going fast, five on track',
      [limit('Eating out', 90), ...['A', 'B', 'C', 'D', 'E'].map((n) => limit(n, 30))],
      'Eating out is going fast. The other five are on track.',
    ],
    [
      'one going fast, one on track',
      [limit('Fuel', 90), limit('Fun', 20)],
      'Fuel is going fast. The other one is on track.',
    ],
    [
      'two flagged, one on track',
      [limit('A', 120), limit('B', 90), limit('C', 10)],
      'Two limits are over or going fast. The other one is on track.',
    ],
    ['all on track', [limit('A', 10), limit('B', 20), limit('C', 30)], 'All three are on track.'],
    ['one limit on track', [limit('Groceries', 10)], 'Groceries is on track.'],
    ['all flagged', [limit('A', 120), limit('B', 130)], 'Two limits are over.'],
    ['none', [], ''],
  ] as const)('says %s', (_what, categories, words) => {
    expect(limitsSentence(categories)).toBe(words);
  });
});

describe('wentSentence', () => {
  it('names the biggest share', () => {
    expect(wentSentence([{ id: 'a', name: 'Groceries', percent: 45 }])).toBe(
      'Groceries took the most: 45% of what was spent.',
    );
  });
  it('says nothing when nothing was spent', () => {
    expect(wentSentence([])).toBe('');
  });
});
