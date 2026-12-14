import { Anchor, Center, Stack, Text, Title } from '@mantine/core';
import { Link } from 'react-router';

/**
The page for an address nothing lives at.
*/
export function NotFound() {
  return (
    <Center h="100vh" p="md">
      <Stack align="center" gap="sm">
        <Title order={1} size="h2">
          Page not found
        </Title>
        <Text c="dimmed">Nothing lives at this address.</Text>
        <Anchor component={Link} to="/">
          Back to the wall
        </Anchor>
      </Stack>
    </Center>
  );
}
