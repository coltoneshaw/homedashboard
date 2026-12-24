import type { CalendarEvent } from '@/lib/wire';
import { addDays, weekdayShortDay } from '@/lib/dates';
import { useFamily, useNow } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Sheet, StepNav, WeekAgenda } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { agendaOf, datesOf, monthAround, monthFrom } from './calendarViews';
import { AddButtons } from './AddButtons';
import { useAdding } from './useAdding';
import { usePicked } from './usePicked';
import { useStepped } from './useStepped';
import { useCalendarEvents } from './useCalendar';

/**
The week opened full screen: a small month and the dates that matter
across the top, the seven days as columns below. Back and next step a week
at a time, Today comes home, and the small month steps on its own.
*/
export function WeekSheet({ subject, onClose }: SheetProperties) {
  const now = useNow();
  const family = useFamily();
  const [weeks, setWeeks] = useStepped();
  const [months, setMonths] = useStepped();
  const from = addDays(now.today, weeks * 7);
  const to = addDays(from, 6);
  const month = monthFrom(from, months);
  const range = monthAround(month);
  const week = useCalendarEvents(from, to);
  const monthEvents = useCalendarEvents(range.from, range.to);
  const { onPick, details } = usePicked([
    ...(week.data?.events ?? []),
    ...(monthEvents.data?.events ?? []),
  ]);
  const { add, actions, adding } = useAdding();
  const step = (by: -1 | 1) => {
    setWeeks(weeks + by);
    setMonths(0);
  };
  // The list starts at the week when the month shown holds it, else it is the whole month.
  const listFrom = from > range.from && from <= range.to ? from : range.from;
  // The week's own dates count even where they run past the month shown (Dec 28 to Jan 3).
  const datesShown = (weekEvents: readonly CalendarEvent[]) => {
    const all = [
      ...datesOf(monthEvents.data?.events ?? [], range.from, range.to, now.timezone),
      ...(months === 0 ? datesOf(weekEvents, from, to, now.timezone) : []),
    ];
    return all
      .filter((date, index) => all.findIndex((other) => other.id === date.id) === index)
      .toSorted((a, b) => a.on.localeCompare(b.on));
  };
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title={weeks === 0 ? 'This week' : 'Week'}
      aside={`${weekdayShortDay(from)} to ${weekdayShortDay(to)}`}
      {...(actions && { actions: <AddButtons actions={actions} /> })}
    >
      <QueryState query={week}>
        {(list) => {
          const dates = datesShown(list.events);
          return (
            <WeekAgenda
              month={{
                month,
                today: now.today,
                week: { from, to },
                marked: dates.map((date) => date.on),
                onStep: (by) => {
                  setMonths(months + by);
                },
              }}
              dates={dates.filter((date) => date.on >= listFrom)}
              days={agendaOf(list.events, family.people, from, now.today, now.timezone)}
              nav={
                <StepNav
                  unit="week"
                  onStep={step}
                  {...(weeks !== 0 && {
                    onToday: () => {
                      setWeeks(0);
                      setMonths(0);
                    },
                  })}
                />
              }
              onPick={onPick}
              {...(add && {
                onAdd: (day: string) => {
                  add(day);
                },
              })}
            />
          );
        }}
      </QueryState>
      {details}
      {adding}
    </Sheet>
  );
}
