import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { Link } from 'react-router';
import type { Day } from '@/lib/dates';
import type { CalendarEvent, CalendarFeed, Repeat } from '@/lib/wire';
import { useFamily, useNow, useShouldShowParentButtons } from '@/shared/board';
import { Dialog, Form, Text, TextLink } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import {
  draftOf,
  isEndAfterStart,
  blocksOf,
  inputOf,
  isRuleChanged,
  keepFeed,
  moved,
  newDraft,
  startingFeed,
  writableOf,
} from './eventDraft';
import type { EventDraft, WriteBlock } from './eventDraft';
import { SeriesChoice } from './SeriesChoice';
import { useAddEvent, useCalendarFeeds, useChangeEvent } from './useCalendar';

/**
What the form opens on: a new event at a day and a time, or one to change.
*/
export type Opening =
  | { kind: 'add'; day: Day; minutes: number }
  | { kind: 'edit'; event: CalendarEvent; entryId: number; repeat: Repeat | undefined };

const NO_END = 'It cannot end before it starts.';

/**
The rule an edit opened with: null for an event that happens once. A
repeating event whose rule the server could not read keeps it as it is, so
it has none to change.
*/
function ruleOf(opening: Opening): Repeat | null | undefined {
  return opening.kind === 'add' ? undefined : (opening.repeat ?? null);
}

function isRuleHidden(opening: Opening): boolean {
  return opening.kind === 'edit' && opening.event.isRepeating && opening.repeat === undefined;
}

function fieldsFor(
  isNew: boolean,
  hasRule: boolean,
  choices: readonly { value: string; label: string }[],
): FormField<EventDraft>[] {
  const isTimed = (draft: EventDraft) => !draft.isAllDay;
  const repeat: FormField<EventDraft> = {
    kind: 'repeat',
    key: 'repeat',
    label: 'Repeat',
    start: (draft) => draft.day,
  };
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
      ? ([{ kind: 'select', key: 'feedId', label: 'Calendar', options: choices }] as const)
      : []),
    ...(hasRule ? [repeat] : []),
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
      : draftOf(opening.event, now.timezone, opening.repeat),
  );
  const was = ruleOf(opening);
  const [problem, setProblem] = useState<string>();
  const [isAsking, setIsAsking] = useState(false);
  const add = useAddEvent();
  const change = useChangeEvent();
  const save = async (value: EventDraft, isEvery: boolean) => {
    setProblem(undefined);
    const body = inputOf(value, now.timezone, was);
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
        fields={fieldsFor(isNew, !isRuleHidden(opening), choices)}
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
            // A new rule is the whole series's, so there is nothing to ask.
            if (isRuleChanged(value, was ?? null)) return save(value, true);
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

/**
What each reason says, and where a parent mends it.
*/
const why: Record<
  WriteBlock | 'other',
  { sentence: string; mend?: { to: string; label: string; hint?: string } }
> = {
  readOnlyGrant: {
    sentence: 'Google lets the wall read only.',
    // Google asks for every permission again on a reconnect, so a parent is told which one matters.
    mend: {
      to: '/admin/integrations',
      label: 'Reconnect',
      hint: 'Connect again and check the box that lets it change events.',
    },
  },
  readOnlyCalendar: {
    sentence: 'Google lets the wall read these calendars only.',
    mend: { to: '/admin/calendar', label: 'Admin, Calendar' },
  },
  notShown: {
    sentence: 'These calendars are hidden on the wall.',
    mend: { to: '/admin/calendar', label: 'Admin, Calendar' },
  },
  private: {
    sentence: 'These calendars are kept private on the wall.',
    mend: { to: '/admin/calendar', label: 'Admin, Calendar' },
  },
  notConnected: {
    sentence: 'Google is not connected.',
    mend: { to: '/admin/integrations', label: 'Connect' },
  },
  // A reason from a newer server than this screen knows.
  other: {
    sentence: 'Google or the wall does not allow adding here.',
    mend: { to: '/admin/calendar', label: 'Admin, Calendar' },
  },
};

function NoCalendar({ feeds }: { feeds: readonly CalendarFeed[] }) {
  const isParent = useShouldShowParentButtons();
  const blocks = blocksOf(feeds);
  // Two reasons mended in one place show its link once, under the first.
  const linked = new Set<string>();
  return (
    <Stack gap="sm">
      <Text kind="strong">No calendar to add to.</Text>
      {blocks.map((block) => {
        const { sentence, mend } = why[block];
        const isLinked = isParent && mend !== undefined && !linked.has(mend.to);
        if (isLinked) linked.add(mend.to);
        return (
          <Stack key={block} gap={0}>
            <Text>{sentence}</Text>
            {isLinked ? (
              <Group gap="xs" wrap="wrap">
                <TextLink component={Link} to={mend.to}>
                  {mend.label}
                </TextLink>
                {mend.hint === undefined ? null : (
                  <Text size="sm" tone="quiet">
                    {mend.hint}
                  </Text>
                )}
              </Group>
            ) : null}
          </Stack>
        );
      })}
      {isParent && blocks.length === 0 ? (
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
          <NoCalendar feeds={list.feeds} />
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
