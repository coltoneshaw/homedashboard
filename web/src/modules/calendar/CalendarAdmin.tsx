import { Stack } from '@mantine/core';
import { IconPencil } from '@tabler/icons-react';
import { useState } from 'react';
import { whenWords } from '@/lib/dates';
import type { CalendarFeed } from '@/lib/wire';
import { useNow } from '@/shared/board';
import { personChoices, PersonCell, useAdminPeople } from '@/shared/admin';
import { DataTable, Dialog, Form, IconButton, Text, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useCalendarFeeds, useSetCalendarFeed } from './useCalendar';

const shows = [
  { value: 'everything', label: 'Everything' },
  { value: 'busy', label: 'Busy only' },
  { value: 'hidden', label: 'Hidden' },
] as const;

interface Draft {
  id: number;
  name: string;
  personId: string;
  shows: string;
}

const wordsFor = (value: string) => shows.find((each) => each.value === value)?.label ?? value;

/**
Admin, Calendar: the calendars the parents' accounts can see, whose each one
is on the wall, and what it shows. A calendar is found when a parent
connects under Integrations, and starts hidden.
*/
export function CalendarAdmin() {
  const feeds = useCalendarFeeds();
  const save = useSetCalendarFeed();
  const people = useAdminPeople();
  const [draft, setDraft] = useState<Draft>();
  const { timezone } = useNow();
  const fields: readonly FormField<Draft>[] = [
    { kind: 'select', key: 'personId', label: 'Whose', options: personChoices(people, 'Everyone') },
    { kind: 'select', key: 'shows', label: 'On the wall', options: shows },
  ];
  const personOf = (id: number | undefined) =>
    people.find((person) => person.id === String(id ?? ''));
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Calendar</Title>
        <Text tone="quiet">
          Calendars that feed the wall. Busy only shows the time without the words. Hidden keeps it
          off the wall. Connect an account under Integrations to find its calendars.
        </Text>
      </Stack>
      <QueryState query={feeds} errorTitle="Could not load the calendars">
        {(list) => (
          <DataTable<CalendarFeed>
            rows={list.feeds}
            rowKey={(feed) => feed.id}
            minWidth={860}
            empty="No calendars yet. Connect Google Calendar under Integrations."
            columns={[
              { header: 'Calendar', cell: (feed) => feed.name, isRowHeader: true },
              {
                header: 'Whose',
                cell: (feed) => <PersonCell person={personOf(feed.personId)} nobody="Everyone" />,
              },
              { header: 'On the wall', cell: (feed) => wordsFor(feed.shows) },
              {
                header: 'Read as',
                cell: (feed) => personOf(feed.readAsPersonId)?.name ?? 'Nobody connected',
              },
              {
                header: 'Events kept',
                cell: (feed) => (feed.shows === 'hidden' ? 'Not read' : String(feed.eventCount)),
              },
              {
                header: 'Last read',
                cell: (feed) =>
                  feed.syncedAt === undefined ? 'Not yet' : whenWords(feed.syncedAt, timezone),
              },
              {
                header: 'Adding events',
                cell: (feed) => (feed.canWrite ? 'Allowed' : 'Read only'),
              },
            ]}
            actions={(feed) => (
              <IconButton
                kind="soft"
                label={`Edit ${feed.name}`}
                onClick={() => {
                  setDraft({
                    id: feed.id,
                    name: feed.name,
                    personId: feed.personId === undefined ? '' : String(feed.personId),
                    shows: feed.shows,
                  });
                }}
              >
                <IconPencil size={18} />
              </IconButton>
            )}
          />
        )}
      </QueryState>
      <Dialog
        opened={draft !== undefined}
        onClose={() => {
          setDraft(undefined);
        }}
        title={`Edit ${draft?.name ?? ''}`}
      >
        {draft ? (
          <Form
            fields={fields}
            value={draft}
            onChange={setDraft}
            error={save.error?.message}
            onSubmit={(done) => {
              save.mutate(
                {
                  id: done.id,
                  shows: done.shows as CalendarFeed['shows'],
                  ...(done.personId !== '' && { personId: Number(done.personId) }),
                },
                {
                  onSuccess: () => {
                    setDraft(undefined);
                  },
                },
              );
            }}
          />
        ) : null}
      </Dialog>
    </Stack>
  );
}
