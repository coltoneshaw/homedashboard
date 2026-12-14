import { Button, Group, Stack, Text, Title } from '@mantine/core';
import { type ReactNode, useEffect, useEffectEvent } from 'react';
import { Link } from 'react-router';
import { useSession } from './useSession';
import { useStepUp } from './useStepUp';

interface RequireParentProperties {
  children: ReactNode;
}

/**
Shows what is inside to a parent only. A parent who is already signed in (a
PIN session, or SSO) passes straight through. On a device the PIN pad opens;
it opens again whenever the PIN session ends while this is on screen.
*/
export function RequireParent({ children }: RequireParentProperties) {
  const { canAdmin } = useSession();
  const stepUp = useStepUp();

  // An effect event, so the pad opens when the session stops being a parent's
  // and not every time the step-up function is made anew.
  const askOnArrival = useEffectEvent(() => {
    void stepUp({ role: 'parent' });
  });
  useEffect(() => {
    if (!canAdmin) askOnArrival();
  }, [canAdmin]);

  if (canAdmin) return children;
  return (
    <Stack align="flex-start" gap="sm" maw={480}>
      <Title order={2}>Parents only</Title>
      <Text c="dimmed">Admin opens with a parent's PIN.</Text>
      <Group>
        <Button
          onClick={() => {
            void stepUp({ role: 'parent' });
          }}
        >
          Enter a PIN
        </Button>
        <Button component={Link} to="/" variant="default">
          Back to the wall
        </Button>
      </Group>
    </Stack>
  );
}
