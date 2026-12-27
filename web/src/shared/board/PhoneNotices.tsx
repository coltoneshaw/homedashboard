import { IconBell, IconBellOff } from '@tabler/icons-react';
import { Box, Group, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import type { ReactNode } from 'react';
import { Button, Icon, Text } from '@/shared/ds';
import type { PhoneState } from './usePush';

const IPHONE_LINE = 'Add to Home Screen for notices';
const DENIED_LINE = {
  phone: 'Notices blocked in Settings',
  device: 'Notices blocked in browser settings',
} as const;

interface PhoneNoticesProperties {
  state: Exclude<PhoneState, 'none'>;
  isBusy: boolean;
  hasFailed: boolean;
  turnOn: () => Promise<void>;
  turnOff: () => Promise<void>;
}

/**
Phone notices in the person's menu: "Notify this phone", "Stop notices on
this phone" ("device" when wider than a phone), or the one line that says
what to do instead.
*/
export function PhoneNotices({
  state,
  isBusy,
  hasFailed,
  turnOn,
  turnOff,
}: PhoneNoticesProperties) {
  if (state === 'iphoneTab')
    return (
      <Line>
        <Text size="sm" tone="quiet">
          {IPHONE_LINE}
        </Text>
      </Line>
    );
  return (
    <ThisDevice
      state={state}
      isBusy={isBusy}
      hasFailed={hasFailed}
      turnOn={turnOn}
      turnOff={turnOff}
    />
  );
}

/**
The control on a phone or a wider device, named for which it is by the
layout's phone breakpoint: a laptop is a device, not a phone.
*/
function ThisDevice({
  state,
  isBusy,
  hasFailed,
  turnOn,
  turnOff,
}: PhoneNoticesProperties & { state: 'denied' | 'off' | 'on' }) {
  const thing = useMediaQuery('(max-width: 48em)', false, { getInitialValueInEffect: false })
    ? 'phone'
    : 'device';
  return state === 'denied' ? (
    <Line>
      <Text size="sm" tone="quiet">
        {DENIED_LINE[thing]}
      </Text>
    </Line>
  ) : (
    <Stack gap="xs">
      {state === 'on' ? (
        <Button
          kind="quiet"
          size="lg"
          justify="start"
          leftSection={<Icon of={IconBellOff} />}
          loading={isBusy}
          onClick={() => void turnOff()}
        >
          {`Stop notices on this ${thing}`}
        </Button>
      ) : (
        <Button
          kind="quiet"
          size="lg"
          justify="start"
          leftSection={<Icon of={IconBell} />}
          loading={isBusy}
          onClick={() => void turnOn()}
        >
          {`Notify this ${thing}`}
        </Button>
      )}
      {hasFailed ? (
        <Line>
          <Text size="sm" tone="urgent">
            {`Could not change notices on this ${thing}.`}
          </Text>
        </Line>
      ) : null}
    </Stack>
  );
}

/*
A line that says why there is no button, beside a crossed bell. It wraps at
the width of the menu around it and never widens it.
*/
function Line({ children }: { children: ReactNode }) {
  return (
    <Group gap="sm" wrap="nowrap" mih="var(--wall-touch)" px="md" w={0} miw="100%">
      <Icon of={IconBellOff} tone="quiet" />
      <Box miw={0}>{children}</Box>
    </Group>
  );
}
