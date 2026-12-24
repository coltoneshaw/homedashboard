import { useModuleSettings, useSaveModuleSettings } from '@/shared/board';

/**
What a parent chose for the calendar. The server keeps the whole object, so a
save sends all of it back.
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

export const leaveMinutesDefault = 30;
export const leaveMinutesLeast = 5;
export const leaveMinutesMost = 180;

/**
What a parent saved, with the calendar month for anything missing or not
recognised.
*/
export function parseCalendarSettings(stored: unknown): CalendarSettings {
  const { monthView, leaveAlert, leaveMinutes } = (stored ?? {}) as Record<string, unknown>;
  const isMinutes =
    typeof leaveMinutes === 'number' &&
    Number.isInteger(leaveMinutes) &&
    leaveMinutes >= leaveMinutesLeast &&
    leaveMinutes <= leaveMinutesMost;
  return {
    monthView: monthView === 'rolling' ? 'rolling' : 'calendar',
    leaveAlert: leaveAlert === true,
    leaveMinutes: isMinutes ? leaveMinutes : leaveMinutesDefault,
  };
}

export function useCalendarSettings(): CalendarSettings {
  return useModuleSettings('calendar', parseCalendarSettings);
}

export function useSaveCalendarSettings() {
  return useSaveModuleSettings<CalendarSettings>('calendar');
}
