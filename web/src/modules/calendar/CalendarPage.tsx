import { BoardPage } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { StepsContext } from './useSteps';
import { DAY, MONTH, WEEK } from './calendarBoardIds';

/**
How the Calendar screen starts: today down the left, the week with its
weather across the top right, and the month under it.
*/
const defaults: readonly Placement[] = [
  { id: DAY, widget: DAY, size: '2x3' },
  { id: WEEK, widget: WEEK, size: '4x1' },
  { id: MONTH, widget: MONTH, size: '4x2' },
];

/**
The Calendar screen: today, this week and this month.
*/
export function CalendarPage() {
  return (
    <StepsContext value>
      <BoardPage board="calendar" defaults={defaults} title="Calendar" />
    </StepsContext>
  );
}
