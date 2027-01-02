import { Group, Stack, UnstyledButton } from '@mantine/core';
import { IconBulb, IconBulbOff, IconPlug, IconPlugOff } from '@tabler/icons-react';
import { Panel, Text, Icon } from '@/shared/ds';
import { NeedsPin } from './NeedsPin';
import { readingWords } from './things';
import type { RoomReading } from './things';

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
  What draws it: a room's lights (the default) or a switch.
  */
  kind?: 'room' | 'plug';
  /**
  The line under the name in place of the count's start: a switch's room.
  */
  where?: string;
  /**
  Home Assistant cannot reach it: it says so, shows no old state and takes no press.
  */
  isUnreachable?: boolean;
  reading?: RoomReading;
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
export function RoomSwitch({
  name,
  on,
  total,
  needsPin,
  isBusy,
  kind = 'room',
  where,
  isUnreachable = false,
  reading,
  onChange,
}: RoomSwitchProperties) {
  const isOn = on > 0 && !isUnreachable;
  const OnIcon = kind === 'room' ? IconBulb : IconPlug;
  const OffIcon = kind === 'room' ? IconBulbOff : IconPlugOff;
  const state = isUnreachable ? 'Not reachable' : standing(on, total);
  const line = [
    ...(where === undefined ? [] : [where]),
    state,
    ...(isUnreachable || !reading ? [] : readingWords(reading)),
  ].join(' · ');
  return (
    <UnstyledButton
      role="switch"
      aria-checked={isOn}
      aria-label={kind === 'room' ? `${name} lights` : name}
      disabled={isBusy || isUnreachable}
      h="100%"
      w="100%"
      mih="calc(var(--wall-touch) * 1.2)"
      onClick={() => {
        onChange(!isOn);
      }}
    >
      <Panel kind={isOn ? 'accent' : 'lane'} p="md" h="100%">
        <Group wrap="nowrap" gap="md" h="100%" align="center">
          <Icon
            of={isOn ? OnIcon : OffIcon}
            size="xl"
            tone={isUnreachable ? 'disabled' : 'inherit'}
          />
          <Stack gap={0} flex={1} miw={0}>
            <Group gap="xs" wrap="nowrap">
              <Text size="lg" kind="strong" lineClamp={1}>
                {name}
              </Text>
              {needsPin ? <NeedsPin /> : null}
            </Group>
            <Text size="sm" tone="quiet" lineClamp={1}>
              {line}
            </Text>
          </Stack>
        </Group>
      </Panel>
    </UnstyledButton>
  );
}
