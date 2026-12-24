import { Stack } from '@mantine/core';
import { updateNow, useUpdateWords, useVersions } from '@/lib/newVersion';
import { Button, Text } from '@/shared/ds';

/**
Which build the server runs and which one this page is, at the foot of the
Admin menu, so "did it update" has an answer. When they differ, Update.
*/
export function VersionLine() {
  const { page, server } = useVersions();
  const words = useUpdateWords();
  if (server === undefined) return null;
  const isBehind = page !== undefined && page !== server;
  return (
    <Stack gap="xs" px="sm" py="xs">
      <Text size="xs" tone="quiet">
        Server {server}
      </Text>
      <Text size="xs" tone="quiet">
        This page {page ?? server}
      </Text>
      {isBehind ? (
        <Button kind="soft" size="xs" onClick={updateNow}>
          {words}
        </Button>
      ) : null}
    </Stack>
  );
}
