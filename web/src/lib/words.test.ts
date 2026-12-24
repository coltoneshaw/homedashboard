import { describe, expect, it } from 'vitest';
import { countOf } from './words';

describe('countOf', () => {
  it.each([
    [1, 'transaction', undefined, '1 transaction'],
    [3, 'transaction', undefined, '3 transactions'],
    [0, 'goal', undefined, '0 goals'],
    [1, 'person', 'people', '1 person'],
    [2, 'person', 'people', '2 people'],
  ])('%d %s says %s', (count, noun, plural, expected) => {
    expect(countOf(count, noun, plural)).toBe(expected);
  });
});
