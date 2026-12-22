import { IconCalendar } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { CalendarPage } from './CalendarPage';
import { calendarSheet, dayWidget, monthWidget, weatherWidget, weekWidget } from './widgets';
import { CalendarAdmin } from './CalendarAdmin';

/**
Today, the week ahead and the month.
*/
export const calendarModule = defineModule({
  id: 'calendar',
  name: 'Calendar',
  nav: { to: '/calendar', label: 'Calendar', icon: IconCalendar },
  routes: [{ path: '/calendar', Component: CalendarPage }],
  widgets: [dayWidget, weekWidget, monthWidget, weatherWidget],
  sheets: [calendarSheet],
  admin: [
    {
      path: 'calendar',
      label: 'Calendar',
      about: 'Which calendars feed the wall and what they show.',
      Component: CalendarAdmin,
    },
  ],
});
