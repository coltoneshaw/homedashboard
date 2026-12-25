import { Box, Loader, Stack, VisuallyHidden } from '@mantine/core';
import {
  IconAlertTriangle,
  IconEyeOff,
  IconLock,
  IconMoodSmile,
  IconPlugConnectedX,
} from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { Icon } from '../base/Icon';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';

interface NoticeProperties {
  /**
  empty: nothing here yet. loading: on its way. waiting: on its way, on a
  tile among many, drawn as a quiet empty space of the tile's size (no
  spinner, the title only for a screen reader), so a board that fetches
  again does not fill with spinners or jump. error: it broke.
  not-connected: this needs something that is not set up yet.
  locked: a parent has to unlock this first. not-shown: this reader is not shown it.
  */
  kind: 'empty' | 'loading' | 'waiting' | 'error' | 'not-connected' | 'locked' | 'not-shown';
  title: string;
  /**
  One plain sentence: what it means and what to do.
  */
  detail?: string;
  /**
  A button: "Try again", "Add the first one".
  */
  action?: ReactNode;
}

const icons = {
  empty: <Icon of={IconMoodSmile} />,
  loading: <Loader size="sm" />,
  waiting: null,
  error: <Icon of={IconAlertTriangle} />,
  'not-connected': <Icon of={IconPlugConnectedX} />,
  locked: <Icon of={IconLock} />,
  'not-shown': <Icon of={IconEyeOff} />,
} as const;

/**
What a block shows when it has nothing to show. Always says why in plain
words; an error is never a blank space.
*/
export function Notice({ kind, title, detail, action }: NoticeProperties) {
  if (kind === 'waiting') return <Waiting title={title} />;
  return (
    <Panel kind="dashed" p="xl" role={kind === 'error' ? 'alert' : 'status'}>
      <Stack gap="xs" align="center" ta="center">
        {icons[kind]}
        <Title order={4}>{title}</Title>
        {detail ? <Text tone="quiet">{detail}</Text> : null}
        {action}
      </Stack>
    </Panel>
  );
}

/**
How long a waiting tile stays quiet before it says it is loading.
*/
export const WAITING_SAYS_LOADING_MS = 1000;

/**
A waiting tile: an empty space of the tile's size, which says "Loading" once
the wait is longer than a blink.
*/
function Waiting({ title }: { title: string }) {
  const [isLong, setIsLong] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => {
      setIsLong(true);
    }, WAITING_SAYS_LOADING_MS);
    return () => {
      clearTimeout(timer);
    };
  }, []);
  return (
    <Box role="status" h="100%" mih="100%">
      <VisuallyHidden>{title}</VisuallyHidden>
      {isLong ? (
        <Text tone="quiet" ta="center" pt="lg">
          Loading
        </Text>
      ) : null}
    </Box>
  );
}
