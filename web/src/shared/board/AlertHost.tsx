import { Affix, Group, Stack } from '@mantine/core';
import { IconAlertTriangle, IconBell } from '@tabler/icons-react';
import { Button, Panel, pick, ReadWords, Text, Title, Icon } from '@/shared/ds';
import classes from './AlertHost.module.css';
import { useFamily } from './useFamily';
import { useClearNotice, useNotices } from './useNotices';
import { NoticeFaces } from './NoticeFaces';

/**
Draws the moments over whatever screen is showing: the doorbell, a timer,
"leave in ten minutes". An event at the attention level is a card at the top
of the screen. An urgent notice of either kind is the same card filled in
coral, and it is the only thing on the wall that is. Each stays until
someone says they have seen it, or until it runs out by itself. When the
family cannot be read, a card says so: the screen has nobody to draw.
*/
export function AlertHost() {
  const notices = useNotices();
  const clear = useClearNotice();
  const family = useFamily();
  const shown = notices.filter((notice) => notice.kind === 'event' || notice.level === 'urgent');
  const isFamilyLost = family.status === 'failed';
  if (!isFamilyLost && shown.length === 0) return null;
  return (
    <Affix
      position={{ top: 0, left: 0, right: 0 }}
      zIndex="var(--mantine-z-index-overlay)"
      className={pick(classes, 'host')}
    >
      <Stack gap="sm" align="center" p="md" role="region" aria-label="Alerts">
        {isFamilyLost ? (
          <Panel className={pick(classes, 'alert')} shadow="md" p="md" role="alert" kind="plain">
            <Group gap="md" wrap="nowrap" justify="space-between">
              <Group gap="md" wrap="nowrap">
                <Icon of={IconAlertTriangle} className={pick(classes, 'icon')} />
                <Title order={4}>Could not load the family</Title>
              </Group>
              <Button flex="none" kind="quiet" onClick={family.retry}>
                Try again
              </Button>
            </Group>
          </Panel>
        ) : null}
        {shown.map((notice) => {
          const isUrgent = notice.level === 'urgent';
          return (
            <Panel
              key={notice.id}
              className={pick(classes, 'alert')}
              shadow="md"
              p="md"
              role={isUrgent ? 'alert' : 'status'}
              kind={isUrgent ? 'urgent' : 'plain'}
            >
              <Group gap="md" wrap="nowrap" justify="space-between">
                <Group gap="md" wrap="nowrap">
                  {isUrgent ? (
                    <Icon of={IconAlertTriangle} className={pick(classes, 'icon')} />
                  ) : (
                    <Icon of={IconBell} className={pick(classes, 'icon')} />
                  )}
                  <Stack gap={0}>
                    <ReadWords
                      says={notice.detail ? `${notice.title}. ${notice.detail}` : notice.title}
                      name={notice.title}
                    >
                      <Title order={4}>{notice.title}</Title>
                      {notice.detail ? <Text>{notice.detail}</Text> : null}
                    </ReadWords>
                  </Stack>
                  <NoticeFaces personIds={notice.personIds} />
                </Group>
                <Button
                  flex="none"
                  kind="quiet"
                  aria-label={`Got it: ${notice.title}`}
                  onClick={() => {
                    clear.mutate(notice.id);
                  }}
                >
                  Got it
                </Button>
              </Group>
            </Panel>
          );
        })}
      </Stack>
    </Affix>
  );
}
