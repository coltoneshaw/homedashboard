import { describe, expect, it } from 'vitest';
import { categoryWords } from './budgetFacts';

describe('categoryWords', () => {
  it.each([
    ['spent past the limit', 101, 50, 'Over the limit'],
    ['spent exactly the limit', 100, 50, 'At the limit'],
    ['nearly at the limit', 90, 50, 'Going fast'],
    ['well behind the month', 20, 50, 'Room to spare'],
    ['keeping pace with the month', 45, 50, 'On track'],
  ] as const)('says %s', (_what, percent, gone, words) => {
    expect(categoryWords(percent, gone)).toBe(words);
  });
});
