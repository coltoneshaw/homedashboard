import type { OutputAsk } from '@/lib/wire';

/**
What each span an output is read over is called in a select.
*/
export const SPAN_LABELS: Readonly<Record<NonNullable<OutputAsk['window']>, string>> = {
  today: 'Today',
  week: 'This week',
  month: 'This month',
  year: 'This year',
};
