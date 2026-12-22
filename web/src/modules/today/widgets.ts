import { defineWidget, noSettings } from '@/shared/board';
import { LeaveTimes, TomorrowsPlan } from './TimedTiles';

export const leaveTimesWidget = defineWidget({
  id: 'today.leave',
  isSample: true,
  name: 'Leave times',
  tone: 'sun',
  sizes: ['2x2', '2x1', '2x3'],
  parse: noSettings,
  Component: LeaveTimes,
});

export const tomorrowsPlanWidget = defineWidget({
  id: 'today.plan',
  isSample: true,
  name: "Tomorrow's plan",
  tone: 'dark',
  sizes: ['2x2', '2x1', '2x3'],
  parse: noSettings,
  Component: TomorrowsPlan,
});
