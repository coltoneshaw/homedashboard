import { useEffect, useRef, useState } from 'react';
import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { IconCircleFilled } from '@tabler/icons-react';
import { minutesOf } from '@/lib/dates';
import type { PersonLog, PersonLogEntry } from '@/lib/wire';
import type { SheetProperties } from '@/shared/board';
import { useFamily, useNow, useOpenSheet, useSession } from '@/shared/board';
import { Badge, Button, Icon, PersonAvatar, Sheet, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { daysOf } from './days';
import { sheetFor } from './links';
import { useLog } from './useLog';
import { useLogSeen } from './useLogSeen';

function timeOf(at: string, timezone: string): string {
  const minutes = minutesOf(at, timezone);
  const hour = Math.floor(minutes / 60);
  const clock = hour % 12 === 0 ? 12 : hour % 12;
  return `${String(clock)}:${String(minutes % 60).padStart(2, '0')} ${hour < 12 ? 'AM' : 'PM'}`;
}

function Row({
  entry,
  isNew,
  timezone,
}: {
  entry: PersonLogEntry;
  isNew: boolean;
  timezone: string;
}) {
  const people = useFamily().people;
  const { open } = useOpenSheet();
  const by = entry.byId === undefined ? undefined : people.find((each) => each.id === entry.byId);
  const sheet = sheetFor(entry.link, entry.personId);
  const body = (
    <Group gap="sm" wrap="nowrap" align="center" w="100%" mih="var(--mantine-spacing-xl)">
      <Box w="var(--mantine-spacing-md)" flex="none" display="flex">
        {isNew ? (
          <span role="img" aria-label="New">
            <Icon of={IconCircleFilled} size="xs" tone="active" />
          </span>
        ) : null}
      </Box>
      <Text size="sm" tone="quiet" miw="5em" flex="none">
        {timeOf(entry.at, timezone)}
      </Text>
      <Text size="md" kind="strong" flex={1} miw={0}>
        {entry.title}
      </Text>
      {entry.isParents ? <Badge tone="plain">Parents</Badge> : null}
      {by ? <PersonAvatar name={by.name} color={by.color} size="sm" /> : null}
    </Group>
  );
  return (
    <Box role="listitem">
      {sheet ? (
        <UnstyledButton
          w="100%"
          ta="left"
          aria-label={entry.title}
          onClick={() => {
            open(sheet.id, sheet.subject);
          }}
        >
          {body}
        </UnstyledButton>
      ) : (
        body
      )}
    </Box>
  );
}

/**
Marks the log seen once, for the person it is about: when they themselves
opened it from a screen that is not kid locked, and only when it held
something new. A parent reading a kid's log, or the bare wall, sends nothing.
*/
function useIsOwnerMarkedSeen(personId: number, page: PersonLog | undefined) {
  const session = useSession().data;
  const seen = useLogSeen();
  const sent = useRef(false);
  const newest = page?.entries[0]?.at;
  const isOwner = session?.personId === personId;
  // A locked screen would ask for a parent's PIN to take a write: do not send one.
  const isHeld = session?.isLocked === true && !session.canAdmin;
  const shouldSend = isOwner && !isHeld && page?.hasNew === true && newest !== undefined;
  useEffect(() => {
    if (!shouldSend || sent.current) return;
    sent.current = true;
    seen.mutate({ personId, upTo: newest });
  }, [shouldSend, personId, newest, seen]);
  return isOwner;
}

function Entries({ personId }: { personId: number }) {
  const query = useLog(personId);
  const now = useNow();
  const first = query.data?.pages[0];
  const isOwner = useIsOwnerMarkedSeen(personId, first);
  // What was new when the sheet opened stays marked for this viewing.
  const [opened, setOpened] = useState<
    { seenAt: string | undefined; hasNew: boolean } | undefined
  >();
  if (opened === undefined && first !== undefined)
    setOpened({ seenAt: first.seenAt, hasNew: first.hasNew });
  const entries = query.data?.pages.flatMap((page) => page.entries) ?? [];
  const days = daysOf(entries, now.today, now.timezone);
  const isNew = (entry: PersonLogEntry) =>
    isOwner &&
    // Their own acts are never new to them; the server leaves them out of hasNew too.
    entry.byId !== undefined &&
    opened?.hasNew === true &&
    (opened.seenAt === undefined || Date.parse(entry.at) > Date.parse(opened.seenAt));
  return (
    <QueryState query={query} errorTitle="Could not load the log">
      {() =>
        entries.length === 0 ? (
          <Text tone="quiet">Nothing yet</Text>
        ) : (
          <Stack gap="lg" maw="calc(var(--mantine-spacing-xl) * 25)" mx="auto" w="100%">
            {days.map((day) => (
              <Stack key={day.day} gap="xs" component="section" aria-label={day.heading}>
                <Title order={2}>{day.heading}</Title>
                <Stack gap="sm" role="list">
                  {day.entries.map((entry) => (
                    <Row
                      key={entry.id}
                      entry={entry}
                      isNew={isNew(entry)}
                      timezone={now.timezone}
                    />
                  ))}
                </Stack>
              </Stack>
            ))}
            {query.hasNextPage ? (
              <Button
                kind="quiet"
                loading={query.isFetchingNextPage}
                onClick={() => {
                  void query.fetchNextPage();
                }}
              >
                More
              </Button>
            ) : null}
          </Stack>
        )
      }
    </QueryState>
  );
}

/**
What happened for one person, newest first and cut into days. The subject is
the person's id. It asks the server when it opens, and when the person
themselves opens it, the entries that were new carry a dot for this viewing
and are marked seen.
*/
export function LogSheetView({ subject, onClose }: SheetProperties) {
  const personId = subject === undefined ? undefined : Number(subject);
  const person = useFamily().people.find((each) => each.id === personId);
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title={person ? `${person.name}'s log` : 'Log'}
      {...(person && { lead: <PersonAvatar name={person.name} color={person.color} size="lg" /> })}
    >
      {personId === undefined ? null : <Entries personId={personId} />}
    </Sheet>
  );
}
