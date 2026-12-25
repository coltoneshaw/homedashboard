import { Box, Group, Loader, Stack, VisuallyHidden } from '@mantine/core';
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
  if (kind === 'waiting') return <Waiting title={title} action={action} />;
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
How long a waiting tile stays quiet before it says it is loading, and how long
before it says it is taking long, with the way to try again.
*/
export const WAITING_SAYS_LOADING_MS = 1000;
export const WAITING_SAYS_LONG_MS = 8000;

/**
A waiting tile: an empty space of the tile's size. After a blink it says
"Loading"; after a long wait it says so in words and offers `action` (try again).
*/
function Waiting({ title, action }: { title: string; action: ReactNode }) {
  const [stage, setStage] = useState<'quiet' | 'loading' | 'long'>('quiet');
  useEffect(() => {
    const loading = setTimeout(() => {
      setStage('loading');
    }, WAITING_SAYS_LOADING_MS);
    const long = setTimeout(() => {
      setStage('long');
    }, WAITING_SAYS_LONG_MS);
    return () => {
      clearTimeout(loading);
      clearTimeout(long);
    };
  }, []);
  return (
    <Box role="status" h="100%" mih="100%">
      <VisuallyHidden>{title}</VisuallyHidden>
      {stage === 'quiet' ? null : (
        // The long stage is the words and the button on one row where they fit, else the button
        // under, close to the top: whole in the smallest tile.
        <Group
          gap="xs"
          justify="center"
          align="center"
          ta="center"
          pt={stage === 'long' ? 'sm' : 'lg'}
        >
          <Text tone="quiet">{stage === 'long' ? 'Still loading' : 'Loading'}</Text>
          {stage === 'long' ? action : null}
        </Group>
      )}
    </Box>
  );
}
