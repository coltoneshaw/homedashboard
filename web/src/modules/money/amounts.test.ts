import { describe, expect, it } from 'vitest';
import { formatCentsShort, formatSpent } from './amounts';

describe('a short amount', () => {
  it.each([
    { name: 'under a thousand is as it is', cents: 90_000, said: '$900' },
    { name: 'a few thousand has one decimal', cents: 592_100, said: '$5.9k' },
    { name: 'a round thousand drops the decimal', cents: 1_000_000, said: '$10k' },
    { name: 'five figures', cents: 1_291_300, said: '$12.9k' },
  ])('$name', ({ cents, said }) => {
    expect(formatCentsShort(cents)).toBe(said);
  });
});

describe('what a limit spent', () => {
  it.each([
    { name: 'in whole dollars when well under', spent: 7340, limit: 80_000, said: '$73' },
    { name: 'in whole dollars when exactly at it', spent: 15_000, limit: 15_000, said: '$150' },
    { name: 'with cents when a little over', spent: 15_020, limit: 15_000, said: '$150.20' },
    { name: 'in whole dollars when plainly over', spent: 36_300, limit: 25_000, said: '$363' },
  ])('$name', ({ spent, limit, said }) => {
    expect(formatSpent(spent, limit)).toBe(said);
  });
});
