import type { OutputAsk } from '@/lib/wire';

/**
Over what a linked number is counted, in the words said under it.
*/
export const SPAN_WORDS: Readonly<Record<NonNullable<OutputAsk['window']>, string>> = {
  today: 'today',
  week: 'this week',
  month: 'this month',
  year: 'this year',
};

/**
How many boxes a row of segments counts at a glance; past that a number or a
ring says it.
*/
export const MOST_SEGMENTS = 30;
