import { Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { PinPad, Text, Title } from '@/shared/ds';
import { useSession, useSessionFollowsRefusals, useStartPin } from './useSession';

interface ParentOnlyProperties {
  /**
  What is behind it, as the question names it: "Admin".
  */
  name: string;
  children: ReactNode;
}

/**
A place only a grown-up goes. On an enrolled screen no parent is signed in
at, or one whose PIN has run out (the server's first refusal says so), it asks for a parent's PIN in place of
what it holds, and shows that once one is accepted. A screen a parent is
on, one with no server and one that was never enrolled see what it holds:
the server is what refuses anyone else.
*/
export function ParentOnly({ name, children }: ParentOnlyProperties) {
  const session = useSession();
  const start = useStartPin();
  useSessionFollowsRefusals();
  if (session.data?.authenticated !== true || session.data.canAdmin) return children;
  return (
    <Stack gap="lg" align="center" py="xl">
      <Title order={2}>{name} needs a parent</Title>
      <Text tone="quiet">Tap your PIN to carry on.</Text>
      <PinPad
        {...(start.error ? { error: start.error.message } : {})}
        onComplete={(pin) => {
          start.mutate({ pin, parentOnly: true });
        }}
      />
    </Stack>
  );
}
