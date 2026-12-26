import { IconCalendarPlus } from '@tabler/icons-react';
import { defineSheet } from '@/shared/board';
import type { AddAction } from '@/shared/board';
import { EventAddSheet } from './EventAddSheet';

/**
The dock's Add for the calendar: an event.
*/
export const eventAddSheet = defineSheet({ id: 'calendar.addEvent', Component: EventAddSheet });

export const calendarAdds: readonly AddAction[] = [
  {
    id: 'calendar.event',
    label: 'Event',
    icon: IconCalendarPlus,
    sheet: eventAddSheet.id,
    who: 'parents',
    rank: 30,
  },
];
