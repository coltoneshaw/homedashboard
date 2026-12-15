import { PageBar, samplePeople, SchemeToggle, WallScreen } from '@/shared/ds';
import { CalendarBoard } from './CalendarBoard';

/**
The Calendar screen, drafted on sample data: today, this week and this month.
*/
export function CalendarPage() {
  return (
    <WallScreen
      active="/calendar"
      people={samplePeople}
      header={<PageBar title="Calendar · December 2026" actions={<SchemeToggle />} />}
    >
      <CalendarBoard />
    </WallScreen>
  );
}
