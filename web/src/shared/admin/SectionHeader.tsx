import { Group, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text, Title } from '@/shared/ds';

/**
The top of a section, in Admin or in a sheet: its title, one quiet line
about it, and an action on the right when it has one.
*/
export function SectionHeader({
  title,
  about,
  action,
}: {
  title: string;
  about?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <Group justify="space-between" align="flex-start">
      <Stack gap={0}>
        <Title order={2}>{title}</Title>
        {about ? <Text tone="quiet">{about}</Text> : null}
      </Stack>
      {action}
    </Group>
  );
}
