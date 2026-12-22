import { Box, Stack, UnstyledButton } from '@mantine/core';
import { Text } from '../base/Text';
import { halves, paint } from '../internal/halves';
import { pick } from '../internal/pick';
import classes from './RollingGrid.module.css';

interface RollingEvent {
  id: string;
  title: string;
  /**
  The day it is on, as YYYY-MM-DD.
  */
  date: string;
  color?: string;
  colors?: readonly string[];
  tag?: string;
}

interface RollingDay {
  date: string;
  /**
  The number to write: 14, or 1 on the first of a month.
  */
  day: number;
  isToday: boolean;
}

interface RollingGridProperties {
  /**
  The weeks, each seven days from Monday.
  */
  weeks: readonly (readonly RollingDay[])[];
  events: readonly RollingEvent[];
  /**
  Called with an event's id when it is pressed.
  */
  onPick?: (id: string) => void;
}

const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

function monthName(date: string): string {
  return months[Number(date.slice(5, 7)) - 1] ?? '';
}

const weekdays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

/**
A run of whole weeks from a Monday, laid out like the month: every day the
same size, today marked, each event in its person's colour. It is the
month's other shape, for a wall that shows what is coming and not the
weeks that are over.
*/
export function RollingGrid({ weeks, events, onPick }: RollingGridProperties) {
  return (
    <Stack gap="xs">
      <Box className={pick(classes, 'grid')}>
        {weekdays.map((name) => (
          <Text
            key={name}
            size="sm"
            kind="strong"
            tone="quiet"
            className={pick(classes, 'weekday')}
          >
            {name}
          </Text>
        ))}
      </Box>
      <Box className={pick(classes, 'grid')}>
        {weeks.flat().map((day) => (
          <Stack
            key={day.date}
            gap="xs"
            className={pick(classes, 'day')}
            data-today={day.isToday || undefined}
          >
            <Text size="sm" kind="strong">
              {day.day}
            </Text>
            {day.day === 1 ? (
              <Text size="xs" tone="quiet" className={pick(classes, 'month')}>
                {monthName(day.date)}
              </Text>
            ) : null}
            {events
              .filter((event) => event.date === day.date)
              .map((event) => {
                const style = halves(event.colors ?? []);
                const body = (
                  <>
                    <span className={pick(classes, 'title')}>{event.title}</span>
                    {event.tag === undefined ? null : (
                      <>
                        <span className={pick(classes, 'tag')}>{event.tag}</span>
                        <span className={pick(classes, 'dot')} aria-hidden="true" />
                      </>
                    )}
                  </>
                );
                const look = {
                  className: pick(classes, 'event'),
                  'data-merged': style ? '' : undefined,
                  style: {
                    ...style,
                    '--event-bg': paint(event.color ?? 'sun'),
                  },
                };
                return onPick ? (
                  <UnstyledButton
                    key={event.id}
                    {...look}
                    onClick={() => {
                      onPick(event.id);
                    }}
                  >
                    {body}
                  </UnstyledButton>
                ) : (
                  <Box key={event.id} {...look}>
                    {body}
                  </Box>
                );
              })}
          </Stack>
        ))}
      </Box>
    </Stack>
  );
}
