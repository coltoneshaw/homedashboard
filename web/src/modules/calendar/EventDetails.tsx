import { Box, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { addDays, dayOf, daySpan, longDay } from '@/lib/dates';
import type { CalendarEvent, CalendarGuest } from '@/lib/wire';
import { useFamily, useNow } from '@/shared/board';
import { Button, Callout, ConfirmDialog, Dialog, PersonAvatar, Text, TextLink } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { isMerged, nearMissesOf } from './calendarViews';
import classes from './EventDetails.module.css';
import { EventForm } from './EventForm';
import type { Opening } from './EventForm';
import { SeriesChoice } from './SeriesChoice';
import { useCalendarEvent, useCalendarEvents, useRemoveEvent } from './useCalendar';
import { useIsParent } from './useIsParent';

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

function Row({
  label,
  children,
  isWide = false,
}: {
  label: string;
  children: ReactNode;
  /**
  The label is a sentence and takes the room it needs.
  */
  isWide?: boolean;
}) {
  return (
    <Box className={classes[isWide ? 'miss' : 'row']}>
      <Text kind="strong" tone="quiet">
        {label}
      </Text>
      <Stack gap={0}>{children}</Stack>
    </Box>
  );
}

/**
Events with the same title on the same day at another time: not merged,
because a merge needs the same title and the same start and end.
*/
function NotMerged({ event }: { event: CalendarEvent }) {
  const { timezone } = useNow();
  const family = useFamily();
  const day = dayOf(event.start, timezone);
  const dayEvents = useCalendarEvents(day, day);
  const misses = nearMissesOf(event, dayEvents.data?.events ?? []);
  if (misses.length === 0) return null;
  return (
    <Stack gap="xs">
      <Text size="sm" kind="strong" tone="quiet" style={{ textTransform: 'uppercase' }}>
        Not merged
      </Text>
      {misses.map((miss) => (
        <Row key={miss.id} isWide label={`${miss.title} ${miss.timeLabel}`}>
          <Text size="sm">
            {family.people
              .filter((person) => miss.personIds.includes(person.id))
              .map((person) => person.name)
              .join(', ') || 'Everyone'}
            : different time, so two events
          </Text>
        </Row>
      ))}
    </Stack>
  );
}

/**
Edit and Delete, for a parent, on an event its calendar lets the wall change.
A repeating event asks whether for this one or every one.
*/
function Changes({
  event,
  entryId,
  onGone,
}: {
  event: CalendarEvent;
  entryId: number;
  onGone: () => void;
}) {
  const remove = useRemoveEvent();
  const [editing, setEditing] = useState<Opening>();
  const [isDeleting, setIsDeleting] = useState(false);
  const drop = (isEvery: boolean) => {
    setIsDeleting(false);
    remove.mutate({ id: entryId, series: isEvery }, { onSuccess: onGone });
  };
  return (
    <Stack gap="sm">
      {remove.error ? (
        <Callout kind="error" title="That did not delete">
          {remove.error.message}
        </Callout>
      ) : null}
      <Group justify="space-between" gap="sm">
        <Button
          kind="soft-danger"
          loading={remove.isPending}
          onClick={() => {
            setIsDeleting(true);
          }}
        >
          Delete
        </Button>
        <Button
          kind="soft"
          onClick={() => {
            setEditing({ kind: 'edit', event, entryId });
          }}
        >
          Edit
        </Button>
      </Group>
      {event.isRepeating ? (
        <SeriesChoice
          doing={isDeleting ? 'Delete' : undefined}
          title={event.title}
          onClose={() => {
            setIsDeleting(false);
          }}
          onPick={drop}
        />
      ) : (
        <ConfirmDialog
          opened={isDeleting}
          title={`Delete ${event.title}?`}
          confirmLabel="Delete"
          kind="danger"
          onConfirm={() => {
            drop(false);
          }}
          onClose={() => {
            setIsDeleting(false);
          }}
        >
          <Text>It is removed from the calendar it is on.</Text>
        </ConfirmDialog>
      )}
      <EventForm
        opening={editing}
        onClose={() => {
          setEditing(undefined);
        }}
      />
    </Stack>
  );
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
  const isParent = useIsParent();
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
            {isMerged(detail.event) && !detail.event.isMasked ? (
              <Group gap="xs" wrap="nowrap">
                {family.people
                  .filter((person) => detail.event.personIds.includes(person.id))
                  .map((person) => (
                    <PersonAvatar key={person.id} name={person.name} color={person.color} />
                  ))}
                <Text>
                  {family.people
                    .filter((person) => detail.event.personIds.includes(person.id))
                    .map((person) => person.name)
                    .join(' and ')}
                </Text>
              </Group>
            ) : null}
            <Row label="When">
              <Text>{when(detail.event, now.timezone)}</Text>
            </Row>
            {detail.location === '' ? null : (
              <Row label="Where">
                <Text>{detail.location}</Text>
              </Row>
            )}
            {isMerged(detail.event) && !detail.event.isMasked ? (
              <>
                {/* Google is the only calendar integration; the source is named person, then provider. */}
                <Row label="On calendars">
                  {detail.event.sources.map((source) => (
                    <Text key={source.feedId}>
                      {`${family.people.find((person) => person.id === source.personId)?.name ?? 'Family'}, Google`}
                    </Text>
                  ))}
                </Row>
                <Box className={classes['note']}>
                  <Text>
                    Shown once because both calendars have the same title and the same start and
                    end. If one calendar changes the time, it shows as two events again.
                  </Text>
                </Box>
                <NotMerged event={detail.event} />
              </>
            ) : null}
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
            {isParent && detail.event.isEditable && detail.event.entryId !== undefined ? (
              <Changes event={detail.event} entryId={detail.event.entryId} onGone={onClose} />
            ) : null}
          </Stack>
        )}
      </QueryState>
    </Dialog>
  );
}
