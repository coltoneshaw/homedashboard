import { Box, Stack } from '@mantine/core';
import { updateNow, useUpdateStatus, useVersions } from '@/lib/newVersion';
import { Button, Text } from '@/shared/ds';

const WORDS = { idle: 'Update', getting: 'Getting the update', failed: 'Try again' } as const;

/**
Which build the server runs and which one this page is, at the foot of the
Admin menu, so "did it update" has an answer. When they differ, Update: it
says "Getting the update" while the new version comes down, and "Update
failed" with Try again if that try did not bring it whole.
*/
export function VersionLine() {
  const { page, server } = useVersions();
  const status = useUpdateStatus();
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
        <>
          <Box role="status">
            {status === 'failed' ? (
              <Text size="xs" tone="attention">
                Update failed
              </Text>
            ) : null}
          </Box>
          <Button kind="soft" size="xs" onClick={updateNow}>
            {WORDS[status]}
          </Button>
        </>
      ) : null}
    </Stack>
  );
}
