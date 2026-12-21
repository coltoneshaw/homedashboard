import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Day } from '@/lib/dates';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { CalendarEventInput, CalendarFeedInput } from '@/lib/wire';

const keys = keysFor('calendar');

/**
How often an open calendar asks again. Asking is also what tells the server
someone is looking, so it reads the calendars every minute meanwhile.
*/
const ASK_EVERY = 60_000;

/**
The calendar for a run of days, both ends included.
*/
export function useCalendarEvents(from: Day, to: Day) {
  return useQuery({
    queryKey: keys.list({ from, to }),
    queryFn: () => api('GET /calendar/events', { query: { from, to } }),
    refetchInterval: ASK_EVERY,
  });
}

/**
One event with all its calendar says about it. Asks nothing until there is
an event to ask about.
*/
export function useCalendarEvent(id: number | undefined) {
  return useQuery({
    queryKey: keys.detail(id ?? 0),
    queryFn: () => api('GET /calendar/events/{id}', { path: { id: id ?? 0 } }),
    enabled: id !== undefined,
  });
}

/**
The calendars the wall can be fed from, for a parent to arrange.
*/
export function useCalendarFeeds() {
  return useQuery({
    queryKey: keys.sub('feeds'),
    queryFn: () => api('GET /calendar/feeds'),
    retry: false,
  });
}

/**
Says whose a calendar is and what it shows.
*/
export function useSetCalendarFeed() {
  return useChange(
    'PUT /calendar/feeds/{id}',
    ({ id, ...body }: CalendarFeedInput & { id: number }) => ({ path: { id }, body }),
  );
}

/**
Adds an event to one of the calendars.
*/
export function useAddCalendarEvent() {
  return useChange('POST /calendar/events', (body: CalendarEventInput) => ({ body }));
}

/**
Changes an event, or moves it to another calendar when the body names one.
`isSeries` changes every occurrence of a repeating event, not just this one.
*/
export function useSetCalendarEvent() {
  return useChange(
    'PUT /calendar/events/{id}',
    ({ id, isSeries, body }: { id: number; isSeries: boolean; body: CalendarEventInput }) => ({
      path: { id },
      body,
      ...(isSeries && { query: { series: true } }),
    }),
  );
}

/**
Removes an event, or every occurrence of a repeating one with `series`.
*/
export function useRemoveCalendarEvent() {
  return useChange(
    'DELETE /calendar/events/{id}',
    ({ id, isSeries }: { id: number; isSeries: boolean }) => ({
      path: { id },
      ...(isSeries && { query: { series: true } }),
    }),
  );
}
