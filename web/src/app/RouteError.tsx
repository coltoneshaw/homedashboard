import { Button, Center, Stack, Text, Title } from '@mantine/core';
import { useRouteError } from 'react-router';

/**
What a screen shows when its page could not load or broke while drawing. The
usual cause on a kiosk is a deploy: the page asks for code the server no
longer has, and loading the page again picks up the new build.
*/
export function RouteError() {
  const error = useRouteError();
  return (
    <Center h="100vh" p="md">
      <Stack align="center" gap="sm">
        <Title order={1} size="h2">
          Something went wrong
        </Title>
        <Text c="dimmed" role="alert">
          {error instanceof Error ? error.message : 'This screen could not be shown.'}
        </Text>
        <Button
          onClick={() => {
            location.reload();
          }}
        >
          Load it again
        </Button>
      </Stack>
    </Center>
  );
}
