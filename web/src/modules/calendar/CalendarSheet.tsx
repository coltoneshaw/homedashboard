import { Sheet } from '@/shared/ds';
import { CalendarBoard } from './CalendarBoard';

interface CalendarSheetProperties {
  isOpen: boolean;
  onClose: () => void;
}

/**
The calendar, full screen. It opens from the schedule and week tiles on Today.
*/
export function CalendarSheet({ isOpen, onClose }: CalendarSheetProperties) {
  return (
    <Sheet isOpen={isOpen} onClose={onClose} title="Calendar" aside="December 2026">
      <CalendarBoard />
    </Sheet>
  );
}
