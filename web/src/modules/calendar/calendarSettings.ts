import { moduleSettings } from '@/shared/board';

/**
What a parent chose for the calendar. A save replaces each key it sends and
keeps the rest.
*/
export interface CalendarSettings {
  /**
  How the month is drawn: the calendar month (the standard), or rolling,
  which starts at the start of this week and runs five weeks.
  */
  monthView: 'calendar' | 'rolling';
  /**
  Whether a notice says it is time to leave for an event that has a place.
  */
  leaveAlert: boolean;
  /**
  How many minutes before the event it starts, 5 to 180.
  */
  leaveMinutes: number;
}

const monthViews = [
  { value: 'calendar', label: 'Calendar month' },
  { value: 'rolling', label: 'Rolling' },
] as const;

/**
The month view and time to leave, as Admin asks them. Anything missing or not
recognized is its default: the calendar month, no alert, 30 minutes.
*/
export const calendarSettings = moduleSettings<CalendarSettings>('calendar', {
  // The Go copy of leaveAlert and leaveMinutes: internal/calendar/leave.go,
  // Settings. monthView is the screens' own.
  defaults: { monthView: 'calendar', leaveAlert: false, leaveMinutes: 30 },
  fields: [
    { kind: 'select', key: 'monthView', label: 'Month view', options: monthViews },
    {
      kind: 'switch',
      key: 'leaveAlert',
      label: 'Time to leave',
      description: 'A notice when it is time to leave for an event with a place.',
    },
    {
      kind: 'number',
      key: 'leaveMinutes',
      label: 'Minutes before it starts',
      min: 5,
      max: 180,
      isShown: (settings) => settings.leaveAlert,
    },
  ],
});

export const parseCalendarSettings = calendarSettings.parse;

export function useCalendarSettings(): CalendarSettings {
  return calendarSettings.useSettings();
}
