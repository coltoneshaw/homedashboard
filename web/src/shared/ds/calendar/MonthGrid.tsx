import { UnstyledButton } from '@mantine/core';
import { MonthView } from '@mantine/schedule';
import type { ScheduleEventData } from '@mantine/schedule';
import { pick } from '../internal/pick';
import { halves } from '../internal/halves';
import classes from './MonthGrid.module.css';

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
  /**
  The colours of everyone it is for, when it is on two calendars: drawn side
  by side. Leave out for one person's.
  */
  colors?: readonly string[];
  /**
  A light tag at the end, the initials of who it is for ("A J").
  */
  tag?: string;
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

interface Payload {
  colors: readonly string[];
  tag: string | undefined;
}

/**
A month at a glance, on Mantine's MonthView: every day the same size, weeks
starting on Monday, today marked, and each event in its person's colour
(yellow for the whole family). An event on two calendars is in both colours
with a light tag of initials.
*/
export function MonthGrid({ month, events, onPick }: MonthGridProperties) {
  const items: ScheduleEventData<Payload>[] = events.map((event) => ({
    id: event.id,
    title: event.title,
    start: `${event.date} 00:00:00`,
    end: `${event.date} 23:59:59`,
    color: event.color ?? 'sun',
    variant: 'filled',
    payload: { colors: event.colors ?? [], tag: event.tag },
  }));
  return (
    <MonthView
      date={month}
      events={items}
      renderEvent={(event, properties) => {
        const style = halves((event.payload as Payload | undefined)?.colors ?? []);
        return (
          <UnstyledButton
            {...properties}
            {...(style && {
              className: `${properties.className ?? ''} ${pick(classes, 'merged')}`,
              style: { ...properties.style, ...style },
            })}
          />
        );
      }}
      renderEventBody={(event) => {
        const tag = (event.payload as Payload | undefined)?.tag;
        if (tag === undefined) return event.title;
        return (
          <span className={pick(classes, 'body')}>
            <span className={pick(classes, 'title')}>{event.title}</span>
            <span className={pick(classes, 'tag')}>{tag}</span>
          </span>
        );
      }}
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
