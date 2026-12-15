import { Group, Stack, UnstyledButton } from '@mantine/core';
import { IconBulb, IconBulbOff } from '@tabler/icons-react';
import { Panel, Text } from '@/shared/ds';

interface RoomSwitchProperties {
  name: string;
  /**
  How many of the room's lights are on.
  */
  on: number;
  total: number;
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
export function RoomSwitch({ name, on, total, onChange }: RoomSwitchProperties) {
  const isOn = on > 0;
  return (
    <UnstyledButton
      role="switch"
      aria-checked={isOn}
      aria-label={`${name} lights`}
      h="100%"
      onClick={() => {
        onChange(!isOn);
      }}
    >
      <Panel kind={isOn ? 'accent' : 'lane'} p="md" h="100%">
        <Group wrap="nowrap" gap="md" h="100%" align="center">
          {isOn ? (
            <IconBulb size="1.75em" aria-hidden />
          ) : (
            <IconBulbOff size="1.75em" aria-hidden />
          )}
          <Stack gap={0} flex={1}>
            <Text size="lg" kind="strong">
              {name}
            </Text>
            <Text size="sm" tone="quiet">
              {standing(on, total)}
            </Text>
          </Stack>
        </Group>
      </Panel>
    </UnstyledButton>
  );
}
