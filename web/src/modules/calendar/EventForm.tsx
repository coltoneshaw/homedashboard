import { Stack } from '@mantine/core';
import { useState } from 'react';
import { Link } from 'react-router';
import type { Day } from '@/lib/dates';
import type { CalendarEvent } from '@/lib/wire';
import { useFamily, useNow } from '@/shared/board';
import { Dialog, Form, Text, TextLink } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import {
  draftOf,
  isEndAfterStart,
  inputOf,
  keepFeed,
  moved,
  newDraft,
  repeatOptions,
  startingFeed,
  writableOf,
} from './eventDraft';
import type { EventDraft } from './eventDraft';
import { SeriesChoice } from './SeriesChoice';
import { useAddEvent, useCalendarFeeds, useChangeEvent } from './useCalendar';
import { useIsParent } from './useIsParent';

/**
What the form opens on: a new event at a day and a time, or one to change.
*/
export type Opening =
  | { kind: 'add'; day: Day; minutes: number }
  | { kind: 'edit'; event: CalendarEvent; entryId: number };

const NO_END = 'It cannot end before it starts.';

function fieldsFor(
  isNew: boolean,
  choices: readonly { value: string; label: string }[],
): FormField<EventDraft>[] {
  const isTimed = (draft: EventDraft) => !draft.isAllDay;
  return [
    { kind: 'text', key: 'title', label: 'Title', isRequired: true },
    { kind: 'date', key: 'day', label: 'Day', isRequired: true, isPaired: true },
    { kind: 'date', key: 'endDay', label: 'End day', isRequired: true },
    {
      kind: 'time',
      key: 'start',
      label: 'Start',
      isRequired: true,
      isShown: isTimed,
      isPaired: true,
    },
    { kind: 'time', key: 'end', label: 'End', isRequired: true, isShown: isTimed },
    { kind: 'switch', key: 'isAllDay', label: 'All day' },
    // The calendar says whose it is; a change keeps the calendar it is on.
    ...(isNew
      ? ([
          { kind: 'select', key: 'feedId', label: 'Calendar', options: choices },
          { kind: 'select', key: 'repeats', label: 'Repeat', options: repeatOptions },
        ] as const)
      : []),
  ];
}

function Drafting({
  opening,
  choices,
  onClose,
}: {
  opening: Opening;
  choices: readonly { value: string; label: string }[];
  onClose: () => void;
}) {
  const now = useNow();
  const isNew = opening.kind === 'add';
  const [draft, setDraft] = useState(() =>
    opening.kind === 'add'
      ? newDraft(opening.day, opening.minutes, startingFeed(choices))
      : draftOf(opening.event, now.timezone),
  );
  const [problem, setProblem] = useState<string>();
  const [isAsking, setIsAsking] = useState(false);
  const add = useAddEvent();
  const change = useChangeEvent();
  const save = async (value: EventDraft, isEvery: boolean) => {
    setProblem(undefined);
    const body = inputOf(value, now.timezone, isNew);
    if (opening.kind === 'add') {
      await add.mutateAsync(body);
      keepFeed(value.feedId);
    } else {
      await change.mutateAsync({ id: opening.entryId, series: isEvery, body });
    }
    onClose();
  };
  // A refusal is shown in the form, its values kept.
  const saveKeeping = async (isEvery: boolean) => {
    try {
      await save(draft, isEvery);
    } catch {
      // The mutation holds the server's words, which the form shows.
    }
  };
  const refusal = problem ?? (isNew ? add.error : change.error)?.message;
  return (
    <>
      <Form
        fields={fieldsFor(isNew, choices)}
        value={draft}
        onChange={(next) => {
          setDraft(moved(draft, next));
        }}
        onCancel={onClose}
        error={refusal}
        isBusy={add.isPending || change.isPending}
        onSubmit={(value) => {
          if (!isEndAfterStart(value)) {
            setProblem(NO_END);
            return undefined;
          }
          if (opening.kind === 'edit' && opening.event.isRepeating) {
            setIsAsking(true);
            return undefined;
          }
          return save(value, false);
        }}
      />
      <SeriesChoice
        doing={isAsking ? 'Save' : undefined}
        title={draft.title}
        onClose={() => {
          setIsAsking(false);
        }}
        onPick={(isEvery) => {
          setIsAsking(false);
          void saveKeeping(isEvery);
        }}
      />
    </>
  );
}

function NoCalendar() {
  const isParent = useIsParent();
  return (
    <Stack gap="sm">
      <Text>No calendar to add to.</Text>
      {isParent ? (
        <TextLink component={Link} to="/admin/calendar">
          Admin, Calendar
        </TextLink>
      ) : null}
    </Stack>
  );
}

function Feeds({ opening, onClose }: { opening: Opening; onClose: () => void }) {
  const feeds = useCalendarFeeds();
  const family = useFamily();
  return (
    <QueryState query={feeds}>
      {(list) => {
        const choices = writableOf(list.feeds, family.people);
        return opening.kind === 'add' && choices.length === 0 ? (
          <NoCalendar />
        ) : (
          <Drafting opening={opening} choices={choices} onClose={onClose} />
        );
      }}
    </QueryState>
  );
}

/**
Adds an event to one of the family's calendars, or changes one: its title,
day and times, the calendar it goes on (which says whose it is), and how it
repeats. A refusal shows the server's words, the values kept.
*/
export function EventForm({
  opening,
  onClose,
}: {
  opening: Opening | undefined;
  onClose: () => void;
}) {
  return (
    <Dialog
      opened={opening !== undefined}
      onClose={onClose}
      title={opening?.kind === 'edit' ? 'Edit event' : 'Add event'}
      centered
    >
      {opening ? <Feeds opening={opening} onClose={onClose} /> : null}
    </Dialog>
  );
}
