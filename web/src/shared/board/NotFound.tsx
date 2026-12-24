import { Stack } from '@mantine/core';
import { Link } from 'react-router';
import { Text, TextLink, Title } from '@/shared/ds';

/**
Page not found: an address nothing answers, or a page whose board the server
does not send this reader (GET /boards/{key} answers 404).
*/
export function NotFound() {
  return (
    <Stack align="center" mt="xl">
      <Title order={2}>Page not found</Title>
      <Text tone="quiet">Nothing lives at this address.</Text>
      <TextLink component={Link} to="/">
        Back to the start
      </TextLink>
    </Stack>
  );
}
