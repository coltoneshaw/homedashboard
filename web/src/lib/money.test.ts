import { describe, expect, it } from 'vitest';
import { formatDollars } from './money';

describe('formatDollars', () => {
  it.each([
    [1246, undefined, '$1,246'],
    [1246.5, undefined, '$1,247'],
    [0, undefined, '$0'],
    [1246.5, { cents: true }, '$1,246.50'],
    [3, { cents: true }, '$3.00'],
    [1246.5, { cents: false }, '$1,247'],
    [-1246.5, undefined, '-$1,247'],
    [-1246.5, { cents: true }, '-$1,246.50'],
    [-0, undefined, '-$0'],
  ])('%d with %o reads %s', (value, options, expected) => {
    expect(formatDollars(value, options)).toBe(expected);
  });
});
