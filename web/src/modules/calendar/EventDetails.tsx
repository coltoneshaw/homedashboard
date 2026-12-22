import { Group, Stack } from '@mantine/core';
import { addDays, dayOf, daySpan, longDay } from '@/lib/dates';
import type { CalendarEvent, CalendarGuest } from '@/lib/wire';
import { useFamily, useNow } from '@/shared/board';
import { Dialog, PersonAvatar, Text, TextLink } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { isMerged } from './calendarViews';
import { useCalendarEvent } from './useCalendar';

const answers: Record<CalendarGuest['response'], string> = {
  yes: 'Going',
  no: 'Not going',
  maybe: 'Maybe',
  waiting: 'No answer',
};

/**
When an event is, in words: its day and its times, or the days it runs
across. An all-day event ends at the midnight after its last day.
*/
function when(event: CalendarEvent, timeZone: string): string {
  const first = dayOf(event.start, timeZone);
  const last = event.isAllDay ? addDays(dayOf(event.end, timeZone), -1) : first;
  return last > first ? daySpan(first, last) : `${longDay(first)}, ${event.timeLabel}`;
}

interface EventDetailsProperties {
  /**
  The event to show; nothing is shown without one.
  */
  id: number | undefined;
  onClose: () => void;
}

/**
One event with all its calendar says about it: when, where, the notes and
who is invited.
*/
export function EventDetails({ id, onClose }: EventDetailsProperties) {
  const now = useNow();
  const event = useCalendarEvent(id);
  const family = useFamily();
  return (
    <Dialog
      opened={id !== undefined}
      onClose={onClose}
      title={event.data?.event.title ?? 'Event'}
      centered
    >
      <QueryState query={event}>
        {(detail) => (
          <Stack gap="sm">
            <Text kind="strong">{when(detail.event, now.timezone)}</Text>
            {isMerged(detail.event) && !detail.event.isMasked ? (
              <Stack gap="xs">
                <Group gap="xs" wrap="nowrap">
                  {family.people
                    .filter((person) => detail.event.personIds.includes(person.id))
                    .map((person) => (
                      <PersonAvatar key={person.id} name={person.name} color={person.color} />
                    ))}
                  <Text size="sm">
                    {`On ${String(detail.event.sources.length)} calendars: ${detail.event.sources
                      .map((source) => source.feedName)
                      .join(', ')}`}
                  </Text>
                </Group>
                <Text size="sm" tone="quiet">
                  Shown once because the title and the time are the same on both calendars.
                </Text>
              </Stack>
            ) : null}
            {detail.location === '' ? null : <Text>{detail.location}</Text>}
            {detail.notes === '' ? null : (
              <Text size="sm" style={{ whiteSpace: 'pre-wrap' }}>
                {detail.notes}
              </Text>
            )}
            {detail.guests.length === 0 ? null : (
              <Stack gap={0}>
                {detail.guests.map((guest) => (
                  <Group key={guest.name} gap="xs" justify="space-between" wrap="nowrap">
                    <Text size="sm" truncate>
                      {guest.name}
                    </Text>
                    <Text size="sm" tone="quiet">
                      {answers[guest.response]}
                    </Text>
                  </Group>
                ))}
              </Stack>
            )}
            {detail.link === '' ? null : (
              <TextLink size="sm" href={detail.link} target="_blank" rel="noreferrer">
                Open in Google Calendar
              </TextLink>
            )}
          </Stack>
        )}
      </QueryState>
    </Dialog>
  );
}
