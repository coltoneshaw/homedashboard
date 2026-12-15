import { useState } from 'react';
import { ArrangeButton, Board, Page, useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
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
The Calendar screen, a board drafted on sample data: today, this week and this month.
*/
export function CalendarPage() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('calendar', { defaults });
  return (
    <Page
      title="Calendar · December 2026"
      actions={
        <>
          <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
        </>
      }
    >
      <Board
        layout={layout}
        isArranging={isArranging}
        rows="fit"
        columns={{ base: 1, sm: 2, lg: 6 }}
      />
    </Page>
  );
}
