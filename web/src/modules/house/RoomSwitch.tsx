import { Group, Stack, UnstyledButton } from '@mantine/core';
import { IconBulb, IconBulbOff } from '@tabler/icons-react';
import { Panel, Text, Icon } from '@/shared/ds';
import { NeedsPin } from './NeedsPin';

interface RoomSwitchProperties {
  name: string;
  /**
  How many of the room's lights are on.
  */
  on: number;
  total: number;
  /**
  A light in the room asks for a parent's PIN.
  */
  needsPin: boolean;
  /**
  A change is on its way: the switch waits.
  */
  isBusy: boolean;
  /**
  Called with true to turn the whole room on, false to turn it off.
  */
  onChange: (isOn: boolean) => void;
}

/**
The words under a room's name.
*/
function standing(on: number, total: number): string {
  if (on === 0) return 'Off';
  if (total === 1) return 'On';
  return `${on} of ${total} on`;
}

/**
One room as a big light switch. The whole block is the touch target: lit
and yellow when any light in the room is on, quiet when the room is dark.
*/
export function RoomSwitch({ name, on, total, needsPin, isBusy, onChange }: RoomSwitchProperties) {
  const isOn = on > 0;
  return (
    <UnstyledButton
      role="switch"
      aria-checked={isOn}
      aria-label={`${name} lights`}
      disabled={isBusy}
      h="100%"
      w="100%"
      mih="calc(var(--wall-touch) * 1.2)"
      onClick={() => {
        onChange(!isOn);
      }}
    >
      <Panel kind={isOn ? 'accent' : 'lane'} p="md" h="100%">
        <Group wrap="nowrap" gap="md" h="100%" align="center">
          {isOn ? <Icon of={IconBulb} size="xl" /> : <Icon of={IconBulbOff} size="xl" />}
          <Stack gap={0} flex={1}>
            <Group gap="xs" wrap="nowrap">
              <Text size="lg" kind="strong">
                {name}
              </Text>
              {needsPin ? <NeedsPin /> : null}
            </Group>
            <Text size="sm" tone="quiet">
              {standing(on, total)}
            </Text>
          </Stack>
        </Group>
      </Panel>
    </UnstyledButton>
  );
}
