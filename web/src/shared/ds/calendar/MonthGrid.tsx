import { MonthView } from '@mantine/schedule';
import type { ScheduleEventData } from '@mantine/schedule';

interface MonthEvent {
  id: string;
  title: string;
  /**
  The day it is on, as YYYY-MM-DD.
  */
  date: string;
  /**
  The colour of the person it is for. Leave out for the whole family.
  */
  color?: string;
}

interface MonthGridProperties {
  /**
  Any day in the month to show, as YYYY-MM-DD.
  */
  month: string;
  events: readonly MonthEvent[];
  /**
  Called with an event's id when it is pressed.
  */
  onPick?: (id: string) => void;
}

/**
A month at a glance, on Mantine's MonthView: every day the same size, weeks
starting on Monday, today marked, and each event in its person's colour
(yellow for the whole family).
*/
export function MonthGrid({ month, events, onPick }: MonthGridProperties) {
  const items: ScheduleEventData[] = events.map((event) => ({
    id: event.id,
    title: event.title,
    start: `${event.date} 00:00:00`,
    end: `${event.date} 23:59:59`,
    color: event.color ?? 'sun',
    variant: 'filled',
  }));
  return (
    <MonthView
      date={month}
      events={items}
      {...(onPick && {
        // The wall's views are still pictures unless something can be pressed.
        mode: 'default' as const,
        onEventClick: (event) => {
          onPick(String(event.id));
        },
      })}
    />
  );
}
