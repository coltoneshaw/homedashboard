import { Group } from '@mantine/core';
import { IconCircleCheck } from '@tabler/icons-react';
import { Button, fitToScreen, Icon, Text, TextLink, Title } from '@/shared/ds';
import { Frame } from './Frame';

/**
The claim code, read from across a room: two groups of four, the display
face, and room between the groups in place of a dash.
*/
function Code({ code }: { code: string }) {
  const [first = '', second = ''] = code.split('-');
  return (
    <Group
      gap="0.6em"
      wrap="nowrap"
      aria-label={`${first} ${second}`}
      style={{ fontSize: fitToScreen(260, 0.2), lineHeight: 1 }}
    >
      {[first, second].map((group) => (
        <Title
          key={group}
          order={1}
          fz="inherit"
          lh={1}
          style={{ letterSpacing: '0.08em', fontVariantNumeric: 'tabular-nums' }}
        >
          {group}
        </Title>
      ))}
    </Group>
  );
}

function FirstTime() {
  return (
    <TextLink href="#first-time" size="lg" kind="link">
      First time?
    </TextLink>
  );
}

/**
Screen A: what every browser that is not enrolled shows, in each of its states.
*/
export function ClaimScreen({ state }: { state: string }) {
  if (state === 'claimed') {
    return (
      <Frame>
        <Icon of={IconCircleCheck} size="hero" tone="active" />
        <Title order={1} ta="center">Added</Title>
        <Text size="xl" kind="strong">
          Kitchen tablet
        </Text>
      </Frame>
    );
  }
  if (state === 'ran-out') {
    return (
      <Frame foot={<FirstTime />}>
        <Title order={1} ta="center">Code ran out</Title>
        <Button size="xl">New code</Button>
      </Frame>
    );
  }
  if (state === 'too-many') {
    return (
      <Frame foot={<FirstTime />}>
        <Title order={1} ta="center">Too many codes</Title>
        <Text size="xl" tone="quiet">
          Try again in 4 min
        </Text>
        <Button size="xl" disabled>
          New code
        </Button>
      </Frame>
    );
  }
  return (
    <Frame foot={<FirstTime />}>
      <Title order={2} ta="center">Add this screen</Title>
      <Code code="K7QM-3XPD" />
      <Text size="xl" ta="center">
        Type it in <span style={{ whiteSpace: 'nowrap' }}>Admin › Devices › Add a device</span>
      </Text>
      <Text size="lg" tone="quiet">
        9 min left
      </Text>
    </Frame>
  );
}
