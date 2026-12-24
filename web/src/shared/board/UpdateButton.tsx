import { Box, Group } from '@mantine/core';
import { updateNow, useIsUpdateOverdue, useUpdateStatus } from '@/lib/newVersion';
import { Button, Text } from '@/shared/ds';

const WORDS = { idle: 'Update', getting: 'Getting the update', failed: 'Try again' } as const;

/**
The Update button and what it says: Update, then "Getting the update" while
the new version comes down, or "Update failed" and Try again if that try did
not bring it whole. Tapped, it reloads as soon as the new version is whole
and nobody is in the middle of something. A screen reader hears each change
once.
*/
function UpdateAction({ size }: { size: 'sm' }) {
  const status = useUpdateStatus();
  return (
    <Group gap="xs" wrap="nowrap">
      <Box role="status">
        {status === 'failed' ? (
          <Text size={size} tone="attention">
            Update failed
          </Text>
        ) : null}
      </Box>
      <Button kind="soft" size={size} onClick={updateNow}>
        {WORDS[status]}
      </Button>
    </Group>
  );
}

/**
Shown in the header only when a new version has waited more than a
minute for a quiet moment to reload in.
*/
export function UpdateButton() {
  if (!useIsUpdateOverdue()) return null;
  return <UpdateAction size="sm" />;
}
