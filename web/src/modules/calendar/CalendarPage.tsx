import { BoardPage } from '@/shared/board';
import { StepsContext } from './useSteps';
import { calendarBoard } from './calendarBoard';

/**
The Calendar screen: today, this week and this month.
*/
export function CalendarPage() {
  return (
    <StepsContext value>
      <BoardPage board={calendarBoard.key} defaults={calendarBoard.defaults} title="Calendar" />
    </StepsContext>
  );
}
