import type { Placement } from '@/shared/board';
import { DAY, MONTH, WEEK } from './calendarBoardIds';

/**
How the Calendar screen starts: today down the left, the week with its
weather across the top right, and the month under it.
*/
const defaults: readonly Placement[] = [
  { id: DAY, widget: DAY, size: '2x3' },
  { id: WEEK, widget: WEEK, size: '4x1' },
  { id: MONTH, widget: MONTH, size: '4x3' },
];

/**
The Calendar page's board: what the page draws, and what the platform
fetches before it is opened.
*/
export const calendarBoard = { key: 'calendar', defaults };
