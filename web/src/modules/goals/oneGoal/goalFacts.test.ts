import { describe, expect, it } from 'vitest';
import { inUnits } from './goalFacts';

describe('inUnits', () => {
  // The words on screen for an amount: no trailing zeros, to the places the unit shows.
  it.each([
    { milli: 12_000, decimals: 0, said: '12' },
    { milli: 0, decimals: 0, said: '0' },
    { milli: 0, decimals: 2, said: '0' },
    { milli: 3200, decimals: 1, said: '3.2' },
    { milli: 3200, decimals: 2, said: '3.2' },
    { milli: 3000, decimals: 2, said: '3' },
    { milli: 3140, decimals: 2, said: '3.14' },
    { milli: 3146, decimals: 2, said: '3.15' },
    { milli: 3141, decimals: 3, said: '3.141' },
    { milli: 2500, decimals: 0, said: '3' },
    { milli: 1500, decimals: 0, said: '2' },
    { milli: 1499, decimals: 0, said: '1' },
    { milli: 4, decimals: 2, said: '0' },
    { milli: 1_234_567_000, decimals: 0, said: '1234567' },
    { milli: -4000, decimals: 0, said: '-4' },
    { milli: -3200, decimals: 1, said: '-3.2' },
    // The one change: a half rounds away from zero both ways, as the server does (it was -2).
    { milli: -2500, decimals: 0, said: '-3' },
  ])('says $milli to $decimals places as $said', ({ milli, decimals, said }) => {
    expect(inUnits(milli, decimals)).toBe(said);
  });
});
