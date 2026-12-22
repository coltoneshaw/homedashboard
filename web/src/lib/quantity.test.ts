import { describe, expect, it } from 'vitest';
// The server's own table, read by its test too (internal/quantity/quantity_test.go).
import cases from '../../../internal/quantity/testdata/cases.json';
import { formatQuantity, parseQuantity } from './quantity';

describe('quantity', () => {
  it('has a table that proves something', () => {
    expect(cases.format.length).toBeGreaterThan(0);
    expect(cases.parse.some((row) => row.refused === true)).toBe(true);
    expect(cases.parse.some((row) => row.milli !== undefined)).toBe(true);
  });

  it.each(cases.format)('writes $milli at $decimals places as "$text"', (row) => {
    expect(formatQuantity(row.milli, row.decimals)).toBe(row.text);
  });

  it.each(cases.parse)('reads "$text" as the server does', (row) => {
    // Three places is all a value holds, so this is the server's Parse.
    expect(parseQuantity(row.text, 3)).toBe(row.refused === true ? undefined : row.milli);
  });

  it('refuses more places than it was asked for', () => {
    expect(parseQuantity('3.2', 1)).toBe(3200);
    expect(parseQuantity('3.25', 1)).toBeUndefined();
    expect(parseQuantity('3.25', 2)).toBe(3250);
    expect(parseQuantity('3.250', 2)).toBeUndefined();
    expect(parseQuantity('7', 0)).toBe(7000);
    expect(parseQuantity('7.0', 0)).toBeUndefined();
    expect(parseQuantity('7.', 0)).toBeUndefined();
    // Never more than the three a value holds, whatever is asked.
    expect(parseQuantity('1.2345', 9)).toBeUndefined();
    expect(parseQuantity('1.234', 9)).toBe(1234);
  });

  it('reads nothing as plain nothing, never a negative zero', () => {
    expect(Object.is(parseQuantity('-0', 0), 0)).toBe(true);
    expect(Object.is(parseQuantity('-0.000', 3), 0)).toBe(true);
  });

  it('refuses a value too large to hold exactly', () => {
    expect(parseQuantity('9007199254740.991', 3)).toBe(Number.MAX_SAFE_INTEGER);
    expect(parseQuantity('9007199254740.992', 3)).toBeUndefined();
    expect(parseQuantity('-9007199254740.992', 3)).toBeUndefined();
  });

  it('reads back what it wrote', () => {
    for (const milli of [0, 1, -1, 999, 1000, 3200, -82_500, 1_234_567_890]) {
      expect(parseQuantity(formatQuantity(milli, 3), 3)).toBe(milli);
    }
  });
});
