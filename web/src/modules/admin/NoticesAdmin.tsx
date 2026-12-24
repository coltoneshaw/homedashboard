import { Group, Stack } from '@mantine/core';
import { useRef } from 'react';
import { NoticeFaces, useClearNotice, useNoticeList, useRaiseNotice } from '@/shared/board';
import { Badge, Button, Callout, Notice, Panel, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';

const kindWords = { standing: 'Stays until dealt with', event: 'A moment' } as const;

/**
Admin, Notices: everything the dashboard is telling the family right now,
with a way to take each down, and a test of each level so a parent can see
what one looks like on the wall and whether it reaches a phone.
*/
export function NoticesAdmin() {
  const notices = useNoticeList();
  const clear = useClearNotice();
  // Notices being taken down, kept apart from render so two taps in one tick send one request.
  const going = useRef(new Set<number>());
  const raise = useRaiseNotice();
  const test = (level: 'attention' | 'urgent') => {
    raise.mutate({
      type: 'today.test',
      subject: level,
      kind: 'event',
      level,
      title: level === 'urgent' ? 'This is an urgent test' : 'This is a test',
      detail: 'Sent from Admin. It goes away by itself in a minute.',
      expiresInSeconds: 60,
    });
  };
  return (
    <Stack gap="md">
      <Stack gap={4}>
        <Title order={2}>Notices</Title>
        <Text tone="quiet">
          What the dashboard is telling the family. A count sits on the dock and on a face; a moment
          is drawn over every screen until someone taps Got it.
        </Text>
      </Stack>
      <Group gap="sm">
        <Button
          kind="quiet"
          disabled={raise.isPending}
          onClick={() => {
            test('attention');
          }}
        >
          Send a test
        </Button>
        <Button
          kind="quiet"
          disabled={raise.isPending}
          onClick={() => {
            test('urgent');
          }}
        >
          Send an urgent test
        </Button>
      </Group>
      {(raise.error ?? clear.error) ? (
        <Callout kind="error" title="That did not work">
          {(raise.error ?? clear.error)?.message}
        </Callout>
      ) : null}
      <QueryState query={notices} errorTitle="Could not load the notices">
        {(list) =>
          list.notices.length === 0 ? (
            <Notice kind="empty" title="Nothing is up" />
          ) : (
            <Stack gap="xs" role="list" aria-label="Notices that are up">
              {list.notices.map((notice) => (
                <Panel key={notice.id} kind="outlined" p="md" role="listitem">
                  <Group justify="space-between" wrap="nowrap">
                    <Stack gap={2}>
                      <Group gap="xs">
                        <Text kind="strong">{notice.title}</Text>
                        {notice.level === 'urgent' ? <Badge tone="urgent">Urgent</Badge> : null}
                        {notice.count > 1 ? <Badge tone="plain">{notice.count}</Badge> : null}
                        <NoticeFaces personIds={notice.personIds} />
                      </Group>
                      <Text size="sm" tone="quiet">
                        {`${notice.type} · ${kindWords[notice.kind]}`}
                      </Text>
                    </Stack>
                    <Button
                      flex="none"
                      kind="quiet"
                      aria-label={`Take down: ${notice.title}`}
                      loading={clear.isPending && clear.variables === notice.id}
                      disabled={clear.isPending}
                      onClick={() => {
                        if (going.current.has(notice.id)) return;
                        going.current.add(notice.id);
                        clear.mutate(notice.id, {
                          onSettled: () => {
                            going.current.delete(notice.id);
                          },
                        });
                      }}
                    >
                      Take down
                    </Button>
                  </Group>
                </Panel>
              ))}
            </Stack>
          )
        }
      </QueryState>
    </Stack>
  );
}
