import { Stack } from '@mantine/core';
import { Text, ThemedMantine, Title } from '@/shared/ds';

/**
What a browser the household has not enrolled sees first. It says nothing
about the household: only that this screen is not set up and how it is.
Enrollment is a link, which `homedashboard device add` prints and a parent
opens on the screen, so that is what it says.
*/
export function NotSetUp() {
  return (
    <ThemedMantine surface="admin">
      <Stack align="center" justify="center" gap="md" mih="100vh" p="xl" ta="center">
        <Title order={1}>This screen is not set up yet</Title>
        <Text>A parent makes an enroll link for it. Open the link on this screen.</Text>
        <Text tone="quiet">Parents: run homedashboard device add.</Text>
      </Stack>
    </ThemedMantine>
  );
}
