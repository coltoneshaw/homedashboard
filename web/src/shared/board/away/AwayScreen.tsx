import { Group, Stack } from '@mantine/core';
import { IconAlertTriangle } from '@tabler/icons-react';
import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { qk } from '@/lib/queryKeys';
import { Button, everyday, Icon, Panel, pick, ThemedMantine, Title } from '@/shared/ds';
import classes from '../AlertHost.module.css';
import { IdleScreen } from '../idle/IdleScreen';
import { ParentPinHost } from '../ParentPinHost';
import { useClearNotice, useNoticeList } from '../useNotices';
import { useSetAway } from './useAway';

/**
The wall while the house is away: the clock on a dark ground, the urgent
notices over it, and nothing else. Every board, sheet and answer the wall
held is gone: what was fetched is dropped as the page opens, and only who
the screen is stays. A touch asks for a parent's PIN and turns away off: the
server answers parent_needed, locked or not, and the pad sends the PIN with
that one write. Signing in is closed while away.
*/
export function AwayScreen() {
  const client = useQueryClient();
  const awayChange = useSetAway();
  const [isEmptied, setEmptied] = useState(false);
  useEffect(() => {
    // Only who the screen is stays. The notices are emptied and asked again: now only the urgent ones.
    const kept = new Set([qk.session.all(), qk.notices.all()].map((key) => JSON.stringify(key)));
    client.removeQueries({ predicate: (query) => !kept.has(JSON.stringify(query.queryKey)) });
    client.getMutationCache().clear();
    // The band is drawn only once they are gone, so a notice fetched before away is never shown.
    void client.resetQueries({ queryKey: qk.notices.all(), exact: true }).finally(() => {
      setEmptied(true);
    });
  }, [client]);
  return (
    <ThemedMantine surface={everyday}>
      <IdleScreen
        album={{ kind: 'clock' }}
        canConnect={false}
        isPage
        hint="Away. A parent's PIN opens the wall"
        onWake={() => {
          if (!awayChange.isPending) awayChange.mutate(false);
        }}
        onConnect={() => undefined}
      />
      {isEmptied && <UrgentBand />}
      <ParentPinHost />
    </ThemedMantine>
  );
}

/**
The urgent notices while away: the server sends only those, and only their title.
*/
function UrgentBand() {
  const notices = useNoticeList().data?.notices ?? [];
  const clear = useClearNotice();
  const urgent = notices.filter((notice) => notice.level === 'urgent');
  if (urgent.length === 0) return null;
  return (
    <div className={pick(classes, 'over')}>
      {urgent.map((notice) => (
        <Panel
          key={notice.id}
          className={pick(classes, 'alert')}
          shadow="md"
          p="md"
          role="alert"
          kind="urgent"
        >
          <Group gap="md" wrap="nowrap" justify="space-between">
            <Group gap="md" wrap="nowrap">
              <Icon of={IconAlertTriangle} className={pick(classes, 'icon')} />
              <Stack gap={0}>
                <Title order={4}>{notice.title}</Title>
              </Stack>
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
      ))}
    </div>
  );
}
