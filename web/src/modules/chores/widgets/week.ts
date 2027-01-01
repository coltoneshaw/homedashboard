import { defineWidget } from '@/shared/board';
import { noChores } from './noChores';
import { WeekPreview } from './WeekPreview';
import { WeekTile } from './WeekTile';

/**
The week to show: the one holding `date`, or this week when it is empty.
*/
function parseWeek(raw: unknown): { date: string } {
  const date = typeof raw === 'object' && raw !== null && 'date' in raw ? raw.date : '';
  return { date: typeof date === 'string' ? date : '' };
}

export const weekWidget = defineWidget({
  id: 'chores.week',
  name: 'Jobs this week',
  sizes: ['2x2', '2x1', '1x1'],
  parse: parseWeek,
  emptyState: noChores,
  Preview: WeekPreview,
  Component: WeekTile,
});
