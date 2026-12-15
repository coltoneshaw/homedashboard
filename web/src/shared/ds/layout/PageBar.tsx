import { ActionIcon, Group, Title } from '@mantine/core';
import { IconArrowLeft } from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { useHeaderTools } from './headerTools';

interface PageBarProperties {
  title: string;
  /**
  Shown as a back arrow when given.
  */
  onBack?: () => void;
  /**
  Buttons at the far end. One main action at most.
  */
  actions?: ReactNode;
}

/**
The top of an inner screen: where you are, the way back, and what you can do here.
*/
export function PageBar({ title, onBack, actions }: PageBarProperties) {
  const tools = useHeaderTools();
  return (
    <Group justify="space-between" align="center" gap="lg">
      <Group gap="md" wrap="nowrap">
        {onBack ? (
          <ActionIcon variant="default" size="lg" aria-label="Back" onClick={onBack}>
            <IconArrowLeft aria-hidden />
          </ActionIcon>
        ) : null}
        <Title order={2}>{title}</Title>
      </Group>
      {actions || tools ? (
        <Group gap="sm">
          {actions}
          {tools}
        </Group>
      ) : null}
    </Group>
  );
}
