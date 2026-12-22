import { useModuleSettings, useSaveModuleSettings } from '@/shared/board';

/**
How the calendar's month is drawn: the calendar month (the standard), or
rolling, which starts at the start of this week and runs five weeks.
*/
export interface CalendarSettings {
  monthView: 'calendar' | 'rolling';
}

/**
What a parent saved, with the calendar month for anything missing or not
recognised.
*/
function parseCalendarSettings(stored: unknown): CalendarSettings {
  const view = (stored as { monthView?: unknown } | null | undefined)?.monthView;
  return { monthView: view === 'rolling' ? 'rolling' : 'calendar' };
}

export function useCalendarSettings(): CalendarSettings {
  return useModuleSettings('calendar', parseCalendarSettings);
}

export function useSaveCalendarSettings() {
  return useSaveModuleSettings<CalendarSettings>('calendar');
}
