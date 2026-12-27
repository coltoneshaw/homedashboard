import { describe, expect, it } from 'vitest';
import { HIDDEN_TICK, tickWords } from './trendTicks';

const dollars = (percent: number) => `${String(percent * 4)} dollars`;

describe('tickWords', () => {
  it.each([
    { isHidden: false, percent: 50, words: '200 dollars' },
    { isHidden: false, percent: 0, words: '0 dollars' },
    { isHidden: true, percent: 50, words: HIDDEN_TICK },
    { isHidden: true, percent: 0, words: HIDDEN_TICK },
  ])('hidden $isHidden at $percent says $words', ({ isHidden, percent, words }) => {
    expect(tickWords(dollars, isHidden)(percent)).toBe(words);
  });
});
