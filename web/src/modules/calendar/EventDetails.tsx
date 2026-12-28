import { Box, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { addDays, dayOf, daySpan, longDay } from '@/lib/dates';
import type { CalendarEvent, CalendarGuest, CalendarSeenBy, Repeat } from '@/lib/wire';
import { useAskParent, useFamily, useNow, useShouldShowParentButtons } from '@/shared/board';
import {
  Button,
  FailCallout,
  ConfirmDialog,
  Dialog,
  PersonAvatar,
  Text,
  TextLink,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { isMerged, nearMissesOf } from './calendarViews';
import classes from './EventDetails.module.css';
import { EventForm } from './EventForm';
import type { Opening } from './EventForm';
import { SeriesChoice } from './SeriesChoice';
import { useCalendarEvent, useCalendarEvents, useRemoveEvent } from './useCalendar';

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

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Box className={classes['row']}>
      <Text kind="strong" tone="quiet">
        {label}
      </Text>
      <Stack gap={0}>{children}</Stack>
    </Box>
  );
}

/**
"Alex's", "Alex's and Jo's", "Alex's, Jo's and Fi's".
*/
function whose(names: readonly string[]): string {
  const owned = names.map((name) => `${name}'s`);
  const last = owned.pop();
  if (last === undefined) return '';
  return owned.length === 0 ? last : `${owned.join(', ')} and ${last}`;
}

/**
Whose calendars a merged event is on, from its sources: "Alex's and Jo's
calendars". A calendar with no person is the family's. One whose person is
gone from the family is left out; with nobody left to name, there is no line.
*/
function calendarsOf(
  event: CalendarEvent,
  people: readonly { id: number; name: string }[],
): string | undefined {
  const names = [
    ...new Set(
      event.sources
        .map((source) =>
          source.personId === undefined
            ? 'the family'
            : people.find((each) => each.id === source.personId)?.name,
        )
        .filter((name) => name !== undefined),
    ),
  ];
  if (names.length === 0) return undefined;
  return `${whose(names)} ${names.length === 1 ? 'calendar' : 'calendars'}`;
}

/**
The one line beside a merged event's faces: "On Alex's and Jo's calendars".
*/
function OnCalendars({ event }: { event: CalendarEvent }) {
  const on = calendarsOf(event, useFamily().people);
  return on === undefined ? null : <Text>{`On ${on}`}</Text>;
}

/**
Who sees the event, in one quiet line, from what the server says it is for:
"Everyone sees this", "Only parents see this", "Parents, Alex and Fi see this".
*/
function SeenBy({ seenBy }: { seenBy: CalendarSeenBy }) {
  const { people } = useFamily();
  if (seenBy.audience === 'everyone')
    return (
      <Text size="sm" tone="quiet">
        Everyone sees this
      </Text>
    );
  if (seenBy.audience === 'parents') {
    return (
      <Text size="sm" tone="quiet">
        Only parents see this
      </Text>
    );
  }
  const names = people.filter((person) => seenBy.personIds.includes(person.id)).map((p) => p.name);
  const all = ['Parents', ...names];
  const last = all.pop();
  return (
    <Text size="sm" tone="quiet">
      {`${all.length === 0 ? '' : `${all.join(', ')} and `}${last ?? ''} see this`}
    </Text>
  );
}

/**
Events with the same title on the same day at another time: not merged,
because a merge needs the same title and the same start and end. One plain
line each.
*/
function NotMerged({ event }: { event: CalendarEvent }) {
  const { timezone } = useNow();
  const family = useFamily();
  const day = dayOf(event.start, timezone);
  const dayEvents = useCalendarEvents(day, day);
  const misses = nearMissesOf(event, dayEvents.data?.events ?? []);
  if (misses.length === 0) return null;
  return (
    <Stack gap={0}>
      {misses.map((miss) => {
        const names = family.people
          .filter((person) => miss.personIds.includes(person.id))
          .map((person) => person.name);
        const calendars = names.length === 1 ? 'calendar' : 'calendars';
        const where = names.length === 0 ? '' : ` on ${whose(names)} ${calendars}`;
        return (
          <Text key={miss.id} size="sm" tone="quiet">
            {`${miss.title} ${miss.timeLabel}${where} is a separate event.`}
          </Text>
        );
      })}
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
  repeat,
  onGone,
}: {
  event: CalendarEvent;
  repeat: Repeat | undefined;
  entryId: number;
  onGone: () => void;
}) {
  const remove = useRemoveEvent();
  const [editing, setEditing] = useState<Opening>();
  const parent = useAskParent();
  const [isDeleting, setIsDeleting] = useState(false);
  const drop = (isEvery: boolean) => {
    setIsDeleting(false);
    remove.mutate({ id: entryId, series: isEvery }, { onSuccess: onGone });
  };
  return (
    <Stack gap="sm">
      <FailCallout error={remove.error} />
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
            parent.ask(() => {
              setEditing({ kind: 'edit', event, entryId, repeat });
            });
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
      {parent.gate}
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
  const isParent = useShouldShowParentButtons();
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
                <OnCalendars event={detail.event} />
              </Group>
            ) : null}
            <Row label="When">
              <Text>{when(detail.event, now.timezone)}</Text>
            </Row>
            {detail.event.isRepeating ? (
              <Row label="Repeats">
                {/* A rule the wall cannot read stays as Google has it. */}
                <Text>{detail.repeatLabel === '' ? 'Set in Google' : detail.repeatLabel}</Text>
              </Row>
            ) : null}
            {detail.location === '' ? null : (
              <Row label="Where">
                <Text>{detail.location}</Text>
              </Row>
            )}
            {isMerged(detail.event) && !detail.event.isMasked ? (
              <NotMerged event={detail.event} />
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
            <SeenBy seenBy={detail.seenBy} />
            {detail.link === '' ? null : (
              <TextLink size="sm" href={detail.link} target="_blank" rel="noreferrer">
                Open in Google Calendar
              </TextLink>
            )}
            {isParent && detail.event.isEditable && detail.event.entryId !== undefined ? (
              <Changes
                event={detail.event}
                entryId={detail.event.entryId}
                repeat={detail.repeat}
                onGone={onClose}
              />
            ) : null}
          </Stack>
        )}
      </QueryState>
    </Dialog>
  );
}
