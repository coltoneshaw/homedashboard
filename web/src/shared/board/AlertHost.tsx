import { Group, Portal, Stack } from '@mantine/core';
import { IconAlertTriangle, IconBell } from '@tabler/icons-react';
import { useIsServerAway } from '@/lib/serverAway';
import { Button, Panel, pick, ReadWords, Text, Title, Icon } from '@/shared/ds';
import classes from './AlertHost.module.css';
import { useFamily } from './useFamily';
import { useClearNotice, useNotices } from './useNotices';
import { NoticeFaces } from './NoticeFaces';
import { useIsIdle } from './idle/idleState';
import { useOpenSheet } from './useOpenSheet';
import { AwayLine } from './ServerAway';

/**
Draws the moments in a band under the top bar: the doorbell, a timer,
"leave in ten minutes". The band is part of the page, so the page sits below
it and nothing is covered. While the wall is idle or a sheet is open the
same band is drawn over them instead, at the top of the window, because a
doorbell must never be hidden. Alerts stand side by side where there is room and
one over the next where there is not. An event at the attention level is a card. An urgent notice of either kind is the same card filled in
coral, and it is the only thing on the wall that is. Each stays until
someone says they have seen it, or until it runs out by itself. When the
family cannot be read, a card says so: the screen has nobody to draw. While
the server cannot be reached the band says it once for the page, and the
tiles stay quiet.
*/
export function AlertHost() {
  const notices = useNotices();
  const clear = useClearNotice();
  const family = useFamily();
  const shown = notices.filter((notice) => notice.kind === 'event' || notice.level === 'urgent');
  const isIdle = useIsIdle();
  const { openId } = useOpenSheet();
  const isCovered = isIdle || openId !== undefined;
  const isFamilyLost = family.status === 'failed';
  // Said once for the page, never over the photos or a sheet.
  const isAway = useIsServerAway() && !isCovered;
  if (!isAway && !isFamilyLost && shown.length === 0) return null;
  const band = (
    <div className={pick(classes, isCovered ? 'over' : 'host')} role="region" aria-label="Alerts">
      {isAway ? <AwayLine /> : null}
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
    </div>
  );
  return isCovered ? <Portal>{band}</Portal> : band;
}
