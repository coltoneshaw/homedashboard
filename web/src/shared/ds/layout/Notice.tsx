import { Loader, Stack } from '@mantine/core';
import {
  IconAlertTriangle,
  IconEyeOff,
  IconLock,
  IconMoodSmile,
  IconPlugConnectedX,
} from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { Icon } from '../base/Icon';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';

interface NoticeProperties {
  /**
  empty: nothing here yet. loading: on its way. error: it broke.
  not-connected: this needs something that is not set up yet.
  locked: a parent has to unlock this first. not-shown: this reader is not shown it.
  */
  kind: 'empty' | 'loading' | 'error' | 'not-connected' | 'locked' | 'not-shown';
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
