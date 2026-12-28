import { Box, Group, Stack } from '@mantine/core';
import { updateNow, useUpdateFailure, useUpdateStatus, useVersions } from '@/lib/newVersion';
import { Button, Callout, Text } from '@/shared/ds';

/**
Across the top of Admin while the server runs a newer version than this
page: which two versions, and Update. "Updating" while the new version comes
down; "Update failed" with why, that this page keeps working, and Try again
if its tries did not bring it whole. Up to date, nothing.
*/
export function UpdateBanner() {
  const { page, server } = useVersions();
  const status = useUpdateStatus();
  const why = useUpdateFailure();
  if (page === undefined || server === undefined || page === server) return null;
  if (status === 'failed') {
    return (
      <Box mb="md">
        <Callout kind="error" title="Update failed">
          <Group justify="space-between" align="center" gap="sm">
            <Stack gap={0}>
              {why === undefined ? null : <Text size="sm">{why}</Text>}
              <Text size="sm" tone="quiet">
                Still working on {page}.
              </Text>
            </Stack>
            <Button kind="soft" size="sm" onClick={updateNow}>
              Try again
            </Button>
          </Group>
        </Callout>
      </Box>
    );
  }
  const isGetting = status === 'getting';
  return (
    <Box mb="md">
      <Callout kind="info" title={isGetting ? 'Updating' : 'Update ready'}>
        <Group justify="space-between" align="center" gap="sm">
          <Text size="sm">
            Server {server}, this page {page}
          </Text>
          <Button kind="primary" size="sm" onClick={updateNow} loading={isGetting}>
            {isGetting ? 'Getting the update' : 'Update'}
          </Button>
        </Group>
      </Callout>
    </Box>
  );
}
