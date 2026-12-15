import { IconCalendar } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { CalendarPage } from './CalendarPage';
import { calendarSheet, dayWidget, weekWidget } from './widgets';

/**
Today, the week ahead and the month.
*/
export const calendarModule = defineModule({
  id: 'calendar',
  name: 'Calendar',
  nav: { to: '/calendar', label: 'Calendar', icon: IconCalendar },
  routes: [{ path: '/calendar', Component: CalendarPage }],
  widgets: [dayWidget, weekWidget],
  sheets: [calendarSheet],
});
