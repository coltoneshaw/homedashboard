import { describe, expect, it } from 'vitest';
import { writeNumber } from './writeNumber';
import type { NumberToWrite, WrittenNumber } from './writeNumber';

const jobs = { kind: 'count', one: 'job', many: 'jobs' } as const;
const miles = { kind: 'count', one: 'mile', many: 'miles', decimals: 1 } as const;

describe('writeNumber', () => {
  it.each<{ case: string; number: NumberToWrite; written: WrittenNumber }>([
    {
      case: 'one takes the word for one',
      number: { value: 1, unit: jobs },
      written: { big: '1', small: 'job' },
    },
    {
      case: 'many take the word for many',
      number: { value: 5, unit: jobs, words: 'this week' },
      written: { big: '5', small: 'jobs this week' },
    },
    {
      case: 'none take the word for many',
      number: { value: 0, unit: jobs },
      written: { big: '0', small: 'jobs' },
    },
    {
      case: 'out of a number, the word follows it',
      number: { value: 7, of: 18, unit: jobs },
      written: { big: '7', small: 'of 18 jobs' },
    },
    {
      case: 'out of one',
      number: { value: 0, of: 1, unit: jobs },
      written: { big: '0', small: 'of 1 job' },
    },
    {
      case: 'decimals stop at the unit',
      number: { value: 3.256, unit: miles },
      written: { big: '3.3', small: 'miles' },
    },
    {
      case: 'trailing zeros are dropped',
      number: { value: 3.2, unit: miles },
      written: { big: '3.2', small: 'miles' },
    },
    {
      case: 'thousands are grouped',
      number: { value: 1250, unit: jobs },
      written: { big: '1,250', small: 'jobs' },
    },
    {
      case: 'a percent',
      number: { value: 52, unit: { kind: 'percent' }, words: 'of the limit used' },
      written: { big: '52%', small: 'of the limit used' },
    },
    {
      case: 'a percent over 100 is written as it is',
      number: { value: 120, unit: { kind: 'percent' }, words: 'of the way' },
      written: { big: '120%', small: 'of the way' },
    },
    {
      case: 'money, whole',
      number: { value: 40, unit: { kind: 'money' } },
      written: { big: '$40', small: '' },
    },
    {
      case: 'money with cents, out of',
      number: { value: 12.5, of: 200, unit: { kind: 'money' }, words: 'spent' },
      written: { big: '$12.50', small: 'of $200 spent' },
    },
  ])('$case', ({ number, written }) => {
    expect(writeNumber(number)).toEqual(written);
  });
});
