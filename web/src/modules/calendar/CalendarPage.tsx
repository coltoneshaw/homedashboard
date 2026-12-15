import { PageBar, samplePeople, SchemeToggle } from '@/shared/ds';
import { Screen } from '@/shared/board';
import { CalendarBoard } from './CalendarBoard';

/**
The Calendar screen, drafted on sample data: today, this week and this month.
*/
export function CalendarPage() {
  return (
    <Screen
      active="/calendar"
      people={samplePeople}
      header={<PageBar title="Calendar · December 2026" actions={<SchemeToggle />} />}
    >
      <CalendarBoard />
    </Screen>
  );
}
