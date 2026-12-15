import { createSampleStore } from '@/lib/sampleStore';

/**
A calendar that feeds the wall.
*/
export interface CalendarRow {
  id: string;
  name: string;
  personId: string;
  shows: string;
}

export const calendarShows = ['Everything', 'Busy only', 'Hidden'] as const;

const calendars = createSampleStore<readonly CalendarRow[]>([
  { id: 'c-family', name: 'Family', personId: '', shows: 'Everything' },
  { id: 'c-colton', name: 'Colton, work', personId: '1', shows: 'Busy only' },
  { id: 'c-haley', name: 'Haley, personal', personId: '2', shows: 'Everything' },
  { id: 'c-school', name: 'School', personId: '3', shows: 'Everything' },
  { id: 'c-surprise', name: 'Surprises', personId: '2', shows: 'Hidden' },
]);

/**
The calendars that feed the wall as Admin edits them, until the Calendar endpoints exist.
*/
export function useCalendarRows() {
  return [calendars.useValue(), calendars.set] as const;
}
