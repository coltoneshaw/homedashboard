import { Stack } from '@mantine/core';
import { useVersions } from '@/lib/newVersion';
import { Text } from '@/shared/ds';

/**
Which build the server runs and which one this page is, as a quiet line at
the foot of the Admin menu, so "did it update" has an answer. A newer one is
offered by `UpdateBanner` across the top.
*/
export function VersionLine() {
  const { page, server } = useVersions();
  if (server === undefined) return null;
  return (
    <Stack gap="xs" px="sm" py="xs">
      <Text size="xs" tone="quiet">
        Server {server}
      </Text>
      <Text size="xs" tone="quiet">
        This page {page ?? server}
      </Text>
    </Stack>
  );
}
