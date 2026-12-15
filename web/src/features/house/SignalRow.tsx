import { Group, Paper, Stack, Text } from '@mantine/core';
import type { ReactNode } from 'react';

interface SignalRowProperties {
  icon: ReactNode;
  /**
  What it is: "Garage".
  */
  title: string;
  /**
  How it stands, in plain words: "Open".
  */
  status: string;
  /**
  It needs someone to do something, so the row is coral.
  */
  isUrgent?: boolean;
  /**
  The button or buttons that deal with it.
  */
  action?: ReactNode;
}

/**
One thing about the house and how it stands: a door, the garage, the
heating, the laundry. Coral when it needs attention, quiet when it is fine.
*/
export function SignalRow({ icon, title, status, isUrgent = false, action }: SignalRowProperties) {
  return (
    <Paper
      variant={isUrgent ? 'fill' : 'lane'}
      {...(isUrgent ? { bg: 'var(--mantine-color-coral-filled)' } : {})}
      p="md"
      flex={1}
    >
      <Group wrap="nowrap" gap="md" h="100%" align="center">
        {icon}
        <Stack gap={0} flex={1} miw={0}>
          <Text size="lg" fw={700}>
            {title}
          </Text>
          <Text size="sm" {...(isUrgent ? { fw: 700 } : { c: 'dimmed' })}>
            {status}
          </Text>
        </Stack>
        {action}
      </Group>
    </Paper>
  );
}
