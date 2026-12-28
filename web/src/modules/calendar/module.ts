import { IconCalendar } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { calendarAdds, eventAddSheet } from './adds';
import { calendarBoard } from './calendarBoard';
import { CalendarPage } from './CalendarPage';
import {
  calendarSheet,
  dayWidget,
  monthWidget,
  timerWidget,
  weatherWidget,
  weekSheet,
  weekWidget,
} from './widgets';
import { CalendarAdmin } from './CalendarAdmin';
import { SoundsAdmin } from './SoundsAdmin';

/**
Today, the week ahead and the month.
*/
export const calendarModule = defineModule({
  id: 'calendar',
  name: 'Calendar',
  nav: { to: '/calendar', label: 'Calendar', icon: IconCalendar },
  routes: [{ path: '/calendar', Component: CalendarPage, board: calendarBoard }],
  widgets: [dayWidget, weekWidget, monthWidget, weatherWidget, timerWidget],
  sheets: [calendarSheet, weekSheet, eventAddSheet],
  adds: calendarAdds,
  admin: [
    {
      path: 'calendar',
      group: 'everyday',
      label: 'Calendar',
      about: 'Which calendars feed the wall and what they show.',
      Component: CalendarAdmin,
    },
    {
      path: 'sounds',
      group: 'everyday',
      label: 'Sounds',
      about: 'Chimes before events, mute and quiet hours.',
      Component: SoundsAdmin,
    },
  ],
});
