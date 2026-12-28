import { useEffect, useRef, useState } from 'react';
import { Box, Group, Stack } from '@mantine/core';
import { IconCircleFilled } from '@tabler/icons-react';
import { clockText, minutesOf } from '@/lib/dates';
import type { PersonLog, PersonLogEntry } from '@/lib/wire';
import type { SheetProperties } from '@/shared/board';
import { useFamily, useNow, useOpenSheet, useSession } from '@/shared/board';
import { SectionHeader } from '@/shared/admin';
import {
  Badge,
  Button,
  Icon,
  ListRow,
  Notice,
  PersonAvatar,
  RowList,
  Sheet,
  Text,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { daysOf } from './days';
import { sheetFor } from './links';
import { useLog } from './useLog';
import { useLogSeen } from './useLogSeen';

function timeOf(at: string, timezone: string): string {
  return clockText(minutesOf(at, timezone));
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
  return (
    <ListRow
      name={entry.title}
      nameSize="regular"
      nameWraps
      lead={
        <Group gap="sm" wrap="nowrap" flex="none">
          <Box w="var(--mantine-spacing-md)" flex="none" display="flex">
            {isNew ? (
              <span role="img" aria-label="New">
                <Icon of={IconCircleFilled} size="xs" tone="active" />
              </span>
            ) : null}
          </Box>
          <Text size="sm" tone="quiet" miw="5em">
            {timeOf(entry.at, timezone)}
          </Text>
        </Group>
      }
      value={
        by || entry.isParents ? (
          <>
            {entry.isParents ? <Badge tone="plain">Parents</Badge> : null}
            {by ? <PersonAvatar name={by.name} color={by.color} size="sm" /> : null}
          </>
        ) : undefined
      }
      {...(sheet && {
        onOpen: () => {
          open(sheet.id, sheet.subject);
        },
      })}
    />
  );
}

/**
Marks the log seen once, for the person it is about: when they themselves
opened it from a screen that is not kid locked, and only when it held
something new. A parent reading a kid's log, or the bare wall, sends nothing.
*/
function useMarkSeen(personId: number, page: PersonLog | undefined) {
  const session = useSession().data;
  const seen = useLogSeen();
  const sent = useRef(false);
  // Entries are ordered by id, not time: the newest drawn is the latest `at`.
  const newest = page?.entries
    .map((entry) => entry.at)
    .toSorted((a, b) => Date.parse(a) - Date.parse(b))
    .at(-1);
  const isOwner = session?.personId === personId;
  // A locked screen would ask for a parent's PIN to take a write: do not send one.
  const isHeld = session?.isLocked === true && !session.canAdmin;
  const shouldSend = isOwner && !isHeld && page?.hasNew === true && newest !== undefined;
  useEffect(() => {
    if (!shouldSend || sent.current) return;
    sent.current = true;
    seen.mutate({ personId, upTo: newest });
  }, [shouldSend, personId, newest, seen]);
}

function Entries({ personId }: { personId: number }) {
  const query = useLog(personId);
  const now = useNow();
  const first = query.data?.pages[0];
  useMarkSeen(personId, first);
  // What the server called new when the sheet opened stays marked for this viewing.
  const [opened, setOpened] = useState<ReadonlySet<number> | undefined>();
  if (opened === undefined && first !== undefined) {
    setOpened(new Set(first.entries.filter((entry) => entry.isNew).map((entry) => entry.id)));
  }
  const entries = query.data?.pages.flatMap((page) => page.entries) ?? [];
  const days = daysOf(entries, now.today, now.timezone);
  const isNew = (entry: PersonLogEntry) => opened?.has(entry.id) === true;
  return (
    <QueryState query={query} errorTitle="Could not load the log">
      {() =>
        entries.length === 0 ? (
          <Notice kind="empty" title="Nothing yet" />
        ) : (
          <Stack gap="lg" maw="calc(var(--mantine-spacing-xl) * 25)" mx="auto" w="100%">
            {days.map((day) => (
              <Stack key={day.day} gap="xs" component="section" aria-label={day.heading}>
                <SectionHeader title={day.heading} />
                <RowList label={day.heading}>
                  {day.entries.map((entry) => (
                    <Row
                      key={entry.id}
                      entry={entry}
                      isNew={isNew(entry)}
                      timezone={now.timezone}
                    />
                  ))}
                </RowList>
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
      isPopOut
      isOpen={subject !== undefined}
      onClose={onClose}
      title={person ? `${person.name}'s log` : 'Log'}
      {...(person && { lead: <PersonAvatar name={person.name} color={person.color} size="md" /> })}
    >
      {personId === undefined ? null : <Entries personId={personId} />}
    </Sheet>
  );
}
