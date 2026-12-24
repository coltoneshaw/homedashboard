import { describe, expect, it } from 'vitest';
import { clamp, clampPercent } from './math';

describe('clamp', () => {
  it.each([
    [5, 0, 10, 5],
    [-3, 0, 10, 0],
    [130, 0, 100, 100],
    [0.4, 0, 1, 0.4],
    [1.2, 0, 1, 1],
    [5, 10, 0, 10],
    [NaN, 0, 10, NaN],
  ])('clamp(%d, %d, %d) is %d', (value, low, high, expected) => {
    expect(clamp(value, low, high)).toBe(expected);
  });

  it.each([
    [42, 42],
    [-1, 0],
    [250, 100],
  ])('clampPercent(%d) is %d', (value, expected) => {
    expect(clampPercent(value)).toBe(expected);
  });
});
