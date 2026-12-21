import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { addDays, dayOf, daySpan, longDay } from '@/lib/dates';
import type { CalendarEvent, CalendarEventDetail, CalendarGuest } from '@/lib/wire';
import { useAskParent, useNow } from '@/shared/board';
import { Button, Callout, ConfirmDialog, Dialog, Text, TextLink } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { EventForm } from './EventForm';
import { useCalendarEvent, useRemoveCalendarEvent } from './useCalendar';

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
Change and Remove for an event of a calendar the dashboard may write to. On
the wall they ask for a parent's PIN first, and the server refuses anyone
else. A repeating event asks whether this one or all of them.
*/
function EventActions({ detail, onClose }: { detail: CalendarEventDetail; onClose: () => void }) {
  const { event } = detail;
  const now = useNow();
  const parent = useAskParent('change the calendar');
  const remove = useRemoveCalendarEvent();
  const [isChanging, setIsChanging] = useState(false);
  const [isRemoving, setIsRemoving] = useState(false);
  const id = event.entryId ?? 0;
  const erase = (isSeries: boolean) => {
    setIsRemoving(false);
    remove.mutate({ id, isSeries }, { onSuccess: onClose });
  };
  return (
    <>
      {remove.error ? (
        <Callout kind="error" title="That did not work">
          {remove.error.message}
        </Callout>
      ) : null}
      <Group justify="flex-end">
        <Button
          kind="danger"
          onClick={() => {
            parent.ask(() => {
              setIsRemoving(true);
            });
          }}
        >
          Remove
        </Button>
        <Button
          onClick={() => {
            parent.ask(() => {
              setIsChanging(true);
            });
          }}
        >
          Change
        </Button>
      </Group>
      {parent.gate}
      <EventForm
        opened={isChanging}
        id={id}
        day={dayOf(event.start, now.timezone)}
        onClose={() => {
          setIsChanging(false);
        }}
      />
      {event.isRepeating ? (
        <Dialog
          opened={isRemoving}
          onClose={() => {
            setIsRemoving(false);
          }}
          title={`Remove ${event.title}?`}
          centered
        >
          <Stack gap="sm">
            <Text>It repeats. Remove only this one, or every one in the series?</Text>
            <Group justify="flex-end">
              <Button
                kind="quiet"
                onClick={() => {
                  setIsRemoving(false);
                }}
              >
                Keep it
              </Button>
              <Button
                kind="danger"
                onClick={() => {
                  erase(false);
                }}
              >
                Only this one
              </Button>
              <Button
                kind="danger"
                onClick={() => {
                  erase(true);
                }}
              >
                Every one
              </Button>
            </Group>
          </Stack>
        </Dialog>
      ) : (
        <ConfirmDialog
          opened={isRemoving}
          title={`Remove ${event.title}?`}
          confirmLabel="Remove"
          onConfirm={() => {
            erase(false);
          }}
          onClose={() => {
            setIsRemoving(false);
          }}
        >
          It is removed from its calendar too, and cannot be got back from here.
        </ConfirmDialog>
      )}
    </>
  );
}

/**
One event with all its calendar says about it: when, where, the notes and
who is invited.
*/
export function EventDetails({ id, onClose }: EventDetailsProperties) {
  const now = useNow();
  const event = useCalendarEvent(id);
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
            {detail.event.isEditable && !detail.event.isMasked ? (
              <EventActions detail={detail} onClose={onClose} />
            ) : null}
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
