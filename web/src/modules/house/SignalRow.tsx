import { Group, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { Panel, Text } from '@/shared/ds';

interface SignalRowProperties {
  icon: ReactNode;
  /**
  What it is: "Garage".
  */
  title: string;
  /**
  Something after the title, such as the lock on a thing that asks for a PIN.
  */
  mark?: ReactNode;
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
export function SignalRow({
  icon,
  title,
  mark,
  status,
  isUrgent = false,
  action,
}: SignalRowProperties) {
  return (
    <Panel kind={isUrgent ? 'urgent' : 'lane'} p="md" flex={1}>
      {/* Where the row is too narrow for its words and its buttons side by side, the
      buttons go under the words rather than over them. */}
      <Group wrap="wrap" gap="sm" h="100%" align="center" justify="flex-end">
        <Group wrap="nowrap" gap="md" flex={1} miw="9em" align="center">
          {icon}
          <Stack gap={0} flex={1} miw={0}>
            <Group gap="xs" wrap="nowrap">
              <Text size="lg" kind="strong">
                {title}
              </Text>
              {mark}
            </Group>
            <Text
              size="sm"
              kind={isUrgent ? 'strong' : 'body'}
              tone={isUrgent ? 'plain' : 'quiet'}
              lineClamp={1}
              isWholeOnTap
            >
              {status}
            </Text>
          </Stack>
        </Group>
        {action}
      </Group>
    </Panel>
  );
}
