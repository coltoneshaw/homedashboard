import { defineWidget, noSettings } from '@/shared/board';
import { LeaveTimes, TomorrowsPlan } from './TimedTiles';

/**
When each person leaves this morning, by the first event that names them.
*/
export const leaveTimesWidget = defineWidget({
  id: 'today.leave',
  name: 'Leave times',
  tone: 'sun',
  sizes: ['2x2', '2x1', '2x3'],
  parse: noSettings,
  Component: LeaveTimes,
  emptyState: { 'GET /today/leave-times': () => ({ leaveTimes: [] }) },
});

/**
What tomorrow holds, for the evening.
*/
export const tomorrowsPlanWidget = defineWidget({
  id: 'today.plan',
  name: "Tomorrow's plan",
  tone: 'dark',
  sizes: ['2x2', '2x1', '2x3'],
  parse: noSettings,
  Component: TomorrowsPlan,
  emptyState: { 'GET /today/tomorrow': () => ({ date: '2026-12-15', items: [], more: 0 }) },
});
