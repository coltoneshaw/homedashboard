import { Group, Stack, UnstyledButton } from '@mantine/core';
import { DayView } from '@mantine/schedule';
import type { ScheduleEventData } from '@mantine/schedule';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { PersonAvatar } from '../people/PersonAvatar';
import classes from './DaySchedule.module.css';

interface PersonEvent {
  id: string;
  title: string;
  /**
  Minutes after midnight.
  */
  start: number;
  end: number;
  /**
  A backdrop to the day, such as school: drawn plain, not in the person's colour.
  */
  isBackdrop?: boolean;
  /**
  Where this column's part of an event on two calendars sits in the block
  across the people it is for: the first column draws the whole block, with
  the title and the names; the others keep their place in the markup but are
  not drawn.
  */
  joined?: {
    place: 'start' | 'middle' | 'end';
    names: string;
    /**
    The colour of each person it is for, in column order: the block across
    them is drawn in each person's colour in turn.
    */
    colors: readonly string[];
  };
}

interface SchedulePerson {
  id: number;
  name: string;
  color: string;
  events: readonly PersonEvent[];
}

interface DayScheduleProperties {
  /**
  The day shown, as YYYY-MM-DD.
  */
  date: string;
  people: readonly SchedulePerson[];
  /**
  The hours the schedule covers, 24-hour: 7 and 21 for 7 in the morning to 9 at night.
  */
  fromHour: number;
  toHour: number;
  /**
  Minutes after midnight for the "now" line; leave out to hide it.
  */
  now?: number;
  /**
  Called with an event's id when it is pressed.
  */
  onPick?: (id: string) => void;
}

const two = (value: number) => String(value).padStart(2, '0');
const clock = (minutes: number) => `${two(Math.floor(minutes / 60))}:${two(minutes % 60)}:00`;

/**
"5:00" from minutes after midnight, on the 12-hour clock.
*/
function reads(minutes: number): string {
  const hour = Math.floor(minutes / 60) % 12;
  return `${hour === 0 ? 12 : hour}:${two(minutes % 60)}`;
}

/**
A person's colour as CSS: a Mantine colour name, or a colour as written.
*/
const fill = (color: string) =>
  /^[a-z]+$/i.test(color) ? `var(--mantine-color-${color}-filled)` : color;

/**
An hour or more has room for two lines; anything shorter gets one.
*/
const roomyMinutes = 60;

/**
Everyone's day, a column each, with the clock running down the side. Each
column is Mantine's DayView, so a chip is exactly as tall as the event is
long and overlapping events sit side by side.
*/
export function DaySchedule({
  date,
  people,
  fromHour,
  toHour,
  now,
  onPick,
}: DayScheduleProperties) {
  return (
    <Group gap="xs" wrap="nowrap" align="flex-start" className={pick(classes, 'root')}>
      {people.map((person, index) => {
        const events: ScheduleEventData[] = person.events.map((event) => ({
          id: event.id,
          title: event.title,
          start: `${date} ${clock(event.start)}`,
          end: `${date} ${clock(event.end)}`,
          color: person.color,
          variant: 'filled',
          display: event.isBackdrop ? 'background' : 'default',
          ...(event.joined && { payload: event.joined }),
        }));
        return (
          <Stack
            key={person.id}
            gap="xs"
            className={pick(classes, 'person')}
            data-first={index === 0 || undefined}
          >
            <Stack gap={0} align="center" className={pick(classes, 'who')}>
              <PersonAvatar name={person.name} color={person.color} size="lg" />
              <Title order={4}>{person.name}</Title>
            </Stack>
            <DayView
              date={date}
              events={events}
              startTime={clock(fromHour * 60)}
              endTime={clock(toHour * 60)}
              slotLabelFormat="h"
              withCurrentTimeIndicator={now !== undefined}
              {...(onPick && {
                // A still picture unless something can be pressed.
                mode: 'default' as const,
                onEventClick: (event) => {
                  onPick(String(event.id));
                },
              })}
              {...(now === undefined ? {} : { getCurrentTime: () => `${date} ${clock(now)}` })}
              renderEvent={(event, properties) => {
                const joined = event.payload as PersonEvent['joined'];
                if (!joined) return <UnstyledButton {...properties} />;
                const count = joined.colors.length;
                const stops = joined.colors.map(
                  (each, at) => `${fill(each)} ${(at * 100) / count}% ${((at + 1) * 100) / count}%`,
                );
                return (
                  <UnstyledButton
                    {...properties}
                    aria-label={event.title}
                    data-joined={joined.place}
                    style={{
                      ...properties.style,
                      '--joined-count': count,
                      '--joined-fill': `linear-gradient(to right, ${stops.join(', ')})`,
                    }}
                  />
                );
              }}
              renderEventBody={(event) => {
                const source = person.events.find((candidate) => candidate.id === event.id);
                if (!source) return event.title;
                if (source.joined && source.joined.place !== 'start') return null;
                if (source.joined) {
                  return (
                    <Stack gap={0}>
                      <Text size="sm" kind="strong" truncate lh="xs">
                        {event.title}
                      </Text>
                      <Text size="xs" truncate lh="xs">
                        {reads(source.start)} to {reads(source.end)}
                      </Text>
                      <Text size="xs" truncate lh="xs">
                        {source.joined.names}
                      </Text>
                    </Stack>
                  );
                }
                return source.end - source.start < roomyMinutes ? (
                  <Text size="xs" kind="strong" truncate lh="xs">
                    {event.title} {reads(source.start)}
                  </Text>
                ) : (
                  <Stack gap={0}>
                    <Text size="sm" kind="strong" truncate lh="xs">
                      {event.title}
                    </Text>
                    <Text size="xs" truncate lh="xs">
                      {reads(source.start)} to {reads(source.end)}
                    </Text>
                  </Stack>
                );
              }}
            />
          </Stack>
        );
      })}
    </Group>
  );
}
