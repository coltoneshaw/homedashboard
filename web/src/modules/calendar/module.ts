import { IconCalendar } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { CalendarPage } from './CalendarPage';

/**
Today, the week ahead and the month.
*/
export const calendarModule = defineModule({
  id: 'calendar',
  name: 'Calendar',
  nav: { to: '/calendar', label: 'Calendar', icon: IconCalendar },
  routes: [{ path: '/calendar', Component: CalendarPage }],
});
