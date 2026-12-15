import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import type { Day } from '@/lib/dates';
import { keysFor } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { CalendarFeedInput } from '@/lib/wire';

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
