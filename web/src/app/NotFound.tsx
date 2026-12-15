import { Anchor, Stack } from '@mantine/core';
import { Link } from 'react-router';
import { Text, Title } from '@/shared/ds';

export function NotFound() {
  return (
    <Stack align="center" mt="xl">
      <Title order={2}>Page not found</Title>
      <Text tone="quiet">Nothing lives at this address.</Text>
      <Anchor component={Link} to="/">
        Back to the start
      </Anchor>
    </Stack>
  );
}
