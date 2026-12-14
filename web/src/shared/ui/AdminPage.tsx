import { Group, Stack, Title } from '@mantine/core';
import type { ReactNode } from 'react';

interface AdminPageProperties {
  title: string;
  /**
  Buttons at the right of the title: the page's main actions.
  */
  actions?: ReactNode;
  children: ReactNode;
}

/**
The frame of every Admin page: its title, its actions, then its content.
*/
export function AdminPage({ title, actions, children }: AdminPageProperties) {
  return (
    <Stack maw={1100} gap="md">
      <Group justify="space-between" align="center">
        <Title order={2}>{title}</Title>
        {actions !== undefined && <Group gap="xs">{actions}</Group>}
      </Group>
      {children}
    </Stack>
  );
}
