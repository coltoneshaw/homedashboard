import { Box, Group } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import tickCard from '../theme/components/TickCard.module.css';
import classes from './TickRow.module.css';

interface ActionRowProperties {
  label: string;
  /**
  What sits beside the words: a star count.
  */
  aside?: ReactNode;
  /**
  The one thing to do with it: "I'll do it".
  */
  action?: ReactNode;
}

/**
A row in the same box as a tick row at its small size, for a thing taken with
a button rather than ticked: a job up for grabs.
*/
export function ActionRow({ label, aside, action }: ActionRowProperties) {
  return (
    <Box
      className={`${pick(tickCard, 'card')} ${pick(classes, 'readRow')}`}
      role="group"
      aria-label={label}
    >
      <Group wrap="nowrap" gap="sm" mih="var(--wall-touch)">
        <Text kind="strong" flex={1} miw={0}>
          {label}
        </Text>
        {aside}
        {action}
      </Group>
    </Box>
  );
}
