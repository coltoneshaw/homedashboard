import { Affix, Button, Group, Paper, Stack, Text, Title } from '@mantine/core';
import { IconAlertTriangle, IconBell } from '@tabler/icons-react';
import { pick } from '@/shared/ds';
import classes from './AlertHost.module.css';
import { useClearNotice, useNotices } from './useNotices';

/**
Draws the moments over whatever screen is showing: the doorbell, a timer,
"leave in ten minutes". An event at the attention level is a card at the top
of the screen. An urgent notice of either kind is the same card filled in
coral, and it is the only thing on the wall that is. Each stays until
someone says they have seen it, or until it runs out by itself.
*/
export function AlertHost() {
  const notices = useNotices();
  const clear = useClearNotice();
  const shown = notices.filter((notice) => notice.kind === 'event' || notice.level === 'urgent');
  if (shown.length === 0) return null;
  return (
    <Affix position={{ top: 0, left: 0, right: 0 }} className={pick(classes, 'host')}>
      <Stack gap="sm" align="center" p="md" role="region" aria-label="Alerts">
        {shown.map((notice) => {
          const isUrgent = notice.level === 'urgent';
          return (
            <Paper
              key={notice.id}
              className={pick(classes, 'alert')}
              shadow="md"
              p="md"
              role={isUrgent ? 'alert' : 'status'}
              {...(isUrgent ? { variant: 'fill', bg: 'coral' } : {})}
            >
              <Group gap="md" wrap="nowrap" justify="space-between">
                <Group gap="md" wrap="nowrap">
                  {isUrgent ? (
                    <IconAlertTriangle className={pick(classes, 'icon')} aria-hidden />
                  ) : (
                    <IconBell className={pick(classes, 'icon')} aria-hidden />
                  )}
                  <Stack gap={0}>
                    <Title order={4}>{notice.title}</Title>
                    {notice.detail ? <Text>{notice.detail}</Text> : null}
                  </Stack>
                </Group>
                <Button
                  flex="none"
                  variant="default"
                  aria-label={`Got it: ${notice.title}`}
                  onClick={() => {
                    clear.mutate(notice.id);
                  }}
                >
                  Got it
                </Button>
              </Group>
            </Paper>
          );
        })}
      </Stack>
    </Affix>
  );
}
