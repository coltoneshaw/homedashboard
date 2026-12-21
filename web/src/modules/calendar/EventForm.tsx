import { useState } from 'react';
import { addDays, clockOf, dayOf, instantAt } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { CalendarEventDetail, CalendarEventInput, CalendarFeed } from '@/lib/wire';
import { useNow } from '@/shared/board';
import { Callout, Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import {
  useAddCalendarEvent,
  useCalendarEvent,
  useCalendarFeeds,
  useSetCalendarEvent,
} from './useCalendar';

/**
What is typed into the form. Days and times are what the inputs hold
(`YYYY-MM-DD`, `HH:MM`); the calendar is a feed's id, or empty to leave an
event where it is.
*/
interface Draft {
  title: string;
  feed: string;
  day: Day;
  lastDay: Day;
  isAllDay: boolean;
  startsAt: string;
  endsAt: string;
  repeats: string;
  times: number;
  scope: string;
  location: string;
  notes: string;
}

const REPEATS = [
  { value: '', label: 'Does not repeat' },
  { value: 'daily', label: 'Every day' },
  { value: 'weekly', label: 'Every week' },
  { value: 'monthly', label: 'Every month' },
  { value: 'yearly', label: 'Every year' },
] as const;

const SCOPES = [
  { value: 'one', label: 'Only this one' },
  { value: 'all', label: 'Every one in the series' },
] as const;

const WHERE_IT_IS = { value: '', label: 'Where it is now' };

function blank(day: Day, feeds: readonly CalendarFeed[]): Draft {
  return {
    title: '',
    feed: String(feeds[0]?.id ?? ''),
    day,
    lastDay: day,
    isAllDay: false,
    startsAt: '09:00',
    endsAt: '10:00',
    repeats: '',
    times: 10,
    scope: 'one',
    location: '',
    notes: '',
  };
}

/**
An event as the form starts when it is changed. An all-day event is kept to
the midnight after its last day, which is not a day anyone says.
*/
function draftOf(detail: CalendarEventDetail, timeZone: string): Draft {
  const { event } = detail;
  const day = dayOf(event.start, timeZone);
  const end = dayOf(event.end, timeZone);
  const lastDay = event.isAllDay ? addDays(end, -1) : end;
  return {
    title: event.title,
    feed: '',
    day,
    lastDay: lastDay < day ? day : lastDay,
    isAllDay: event.isAllDay,
    startsAt: event.isAllDay ? '09:00' : clockOf(event.start, timeZone),
    endsAt: event.isAllDay ? '10:00' : clockOf(event.end, timeZone),
    repeats: '',
    times: 10,
    scope: 'one',
    location: detail.location,
    notes: detail.notes,
  };
}

function fieldsFor(
  feeds: readonly CalendarFeed[],
  { isAdding, isRepeating }: { isAdding: boolean; isRepeating: boolean },
): readonly FormField<Draft>[] {
  const calendars = feeds.map((feed) => ({ value: String(feed.id), label: feed.name }));
  return [
    { kind: 'text', key: 'title', label: 'Title', isRequired: true },
    {
      kind: 'select',
      key: 'scope',
      label: 'Change',
      options: SCOPES,
      isShown: () => isRepeating,
    },
    {
      kind: 'select',
      key: 'feed',
      label: 'Calendar',
      options: isAdding ? calendars : [WHERE_IT_IS, ...calendars],
      // A repeating event stays on its calendar.
      isShown: () => !isRepeating,
    },
    { kind: 'date', key: 'day', label: 'Day', isRequired: true },
    { kind: 'switch', key: 'isAllDay', label: 'All day' },
    {
      kind: 'date',
      key: 'lastDay',
      label: 'Last day',
      isRequired: true,
      isShown: (draft) => draft.isAllDay || draft.lastDay !== draft.day,
    },
    {
      kind: 'time',
      key: 'startsAt',
      label: 'Starts',
      isRequired: true,
      isShown: (draft) => !draft.isAllDay,
    },
    {
      kind: 'time',
      key: 'endsAt',
      label: 'Ends',
      isRequired: true,
      isShown: (draft) => !draft.isAllDay,
    },
    {
      kind: 'select',
      key: 'repeats',
      label: 'Repeats',
      options: REPEATS,
      isShown: () => isAdding,
    },
    {
      kind: 'number',
      key: 'times',
      label: 'How many times',
      min: 1,
      max: 365,
      isShown: (draft) => isAdding && draft.repeats !== '',
    },
    { kind: 'text', key: 'location', label: 'Where' },
    { kind: 'textarea', key: 'notes', label: 'Notes' },
  ];
}

/**
What the server is given for a draft: the day and time on the household's
clock as instants. Leaving the calendar empty leaves an event where it is.
*/
function inputOf(draft: Draft, timeZone: string, isAdding: boolean): CalendarEventInput {
  const start = instantAt(draft.day, draft.isAllDay ? '00:00' : draft.startsAt, timeZone);
  const lastDay = draft.lastDay < draft.day ? draft.day : draft.lastDay;
  const end = instantAt(lastDay, draft.isAllDay ? '00:00' : draft.endsAt, timeZone);
  return {
    title: draft.title.trim(),
    start,
    end,
    isAllDay: draft.isAllDay,
    location: draft.location.trim(),
    notes: draft.notes.trim(),
    ...(draft.feed !== '' && { feedId: Number(draft.feed) }),
    ...(isAdding &&
      draft.repeats !== '' && {
        repeats: draft.repeats as NonNullable<CalendarEventInput['repeats']>,
        repeatCount: draft.times,
      }),
  };
}

interface BodyProperties {
  feeds: readonly CalendarFeed[];
  /**
  The event being changed. Left out, a new one is being added.
  */
  detail?: CalendarEventDetail;
  /**
  The day a new event starts on.
  */
  day: Day;
  onDone: () => void;
}

function EventFormBody({ feeds, detail, day, onDone }: BodyProperties) {
  const now = useNow();
  const add = useAddCalendarEvent();
  const set = useSetCalendarEvent();
  const [draft, setDraft] = useState(() =>
    detail ? draftOf(detail, now.timezone) : blank(day, feeds),
  );
  const [problem, setProblem] = useState<string>();
  const isAdding = detail === undefined;
  const isRepeating = detail?.event.isRepeating === true;
  const fields = fieldsFor(feeds, { isAdding, isRepeating });
  const mutation = isAdding ? add : set;

  // Moving the first day takes the last along while they were the same day.
  const change = (next: Draft) => {
    setProblem(undefined);
    const isFollowing =
      next.day !== draft.day && (draft.lastDay === draft.day || draft.lastDay < next.day);
    setDraft(isFollowing ? { ...next, lastDay: next.day } : next);
  };

  const save = (value: Draft) => {
    const body = inputOf(value, now.timezone, isAdding);
    if (body.end < body.start) {
      setProblem('It cannot end before it starts.');
      return;
    }
    if (detail === undefined) {
      add.mutate(body, { onSuccess: onDone });
      return;
    }
    set.mutate(
      { id: detail.event.entryId ?? 0, isSeries: isRepeating && value.scope === 'all', body },
      { onSuccess: onDone },
    );
  };

  return (
    <Form
      fields={fields}
      value={draft}
      onChange={change}
      onSubmit={save}
      submitLabel={isAdding ? 'Add event' : 'Save'}
      onCancel={onDone}
      isBusy={mutation.isPending}
      error={problem ?? mutation.error?.message}
    />
  );
}

interface EventFormProperties {
  opened: boolean;
  /**
  The event to change. Left out, the form adds one.
  */
  id?: number;
  /**
  The day a new event starts on.
  */
  day: Day;
  onClose: () => void;
}

/**
Adds an event to a calendar, or changes one: its title, its day and times,
which calendar it is on, where and the notes. It asks only a parent's
screen, so the calendars it offers are the ones that may be written to.
*/
export function EventForm({ opened, id, day, onClose }: EventFormProperties) {
  const isAdding = id === undefined;
  return (
    <Dialog
      opened={opened}
      onClose={onClose}
      title={isAdding ? 'Add an event' : 'Change the event'}
      centered
    >
      {opened ? <Loaded id={id} day={day} onDone={onClose} /> : null}
    </Dialog>
  );
}

function Loaded({ id, day, onDone }: { id: number | undefined; day: Day; onDone: () => void }) {
  const feeds = useCalendarFeeds();
  const detail = useCalendarEvent(id);
  return (
    <QueryState query={feeds}>
      {(list) => {
        const writable = list.feeds.filter((feed) => feed.canWrite && feed.shows === 'everything');
        if (id === undefined && writable.length === 0) {
          return (
            <Callout kind="attention" title="Nowhere to add it">
              No calendar can be written to. Connect one under Admin, Integrations, and set it to
              show everything.
            </Callout>
          );
        }
        if (id === undefined) {
          return <EventFormBody feeds={writable} day={day} onDone={onDone} />;
        }
        return (
          <QueryState query={detail}>
            {(found) => <EventFormBody feeds={writable} detail={found} day={day} onDone={onDone} />}
          </QueryState>
        );
      }}
    </QueryState>
  );
}
