import { describe, expect, it } from 'vitest';
import { formatCentsShort } from './amounts';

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
