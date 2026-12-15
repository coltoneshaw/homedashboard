import { Alert, Badge, Button, Group, Paper, Stack, Text, Title } from '@mantine/core';
import { useClearNotice, useNoticeList, useRaiseNotice } from '@/shared/board';
import { Notice } from '@/shared/ds';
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
  const raise = useRaiseNotice();
  const test = (level: 'attention' | 'urgent') => {
    raise.mutate({
      type: 'admin.test',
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
        <Text c="dimmed">
          What the dashboard is telling the family. A count sits on the dock and on a face; a moment
          is drawn over every screen until someone taps Got it.
        </Text>
      </Stack>
      <Group gap="sm">
        <Button
          variant="default"
          disabled={raise.isPending}
          onClick={() => {
            test('attention');
          }}
        >
          Send a test
        </Button>
        <Button
          variant="default"
          disabled={raise.isPending}
          onClick={() => {
            test('urgent');
          }}
        >
          Send an urgent test
        </Button>
      </Group>
      {(raise.error ?? clear.error) ? (
        <Alert color="red" title="That did not work" role="alert">
          {(raise.error ?? clear.error)?.message}
        </Alert>
      ) : null}
      <QueryState query={notices} errorTitle="Could not load the notices">
        {(list) =>
          list.notices.length === 0 ? (
            <Notice kind="empty" title="Nothing is up" />
          ) : (
            <Stack gap="xs" role="list" aria-label="Notices that are up">
              {list.notices.map((notice) => (
                <Paper key={notice.id} withBorder p="md" role="listitem">
                  <Group justify="space-between" wrap="nowrap">
                    <Stack gap={2}>
                      <Group gap="xs">
                        <Text fw={700}>{notice.title}</Text>
                        {notice.level === 'urgent' ? <Badge color="red">Urgent</Badge> : null}
                        {notice.count > 1 ? <Badge variant="default">{notice.count}</Badge> : null}
                      </Group>
                      <Text size="sm" c="dimmed">
                        {`${notice.type} · ${kindWords[notice.kind]}`}
                      </Text>
                    </Stack>
                    <Button
                      variant="default"
                      aria-label={`Take down: ${notice.title}`}
                      onClick={() => {
                        clear.mutate(notice.id);
                      }}
                    >
                      Take down
                    </Button>
                  </Group>
                </Paper>
              ))}
            </Stack>
          )
        }
      </QueryState>
    </Stack>
  );
}
