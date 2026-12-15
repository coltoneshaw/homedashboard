import { Breadcrumbs, Group, Stack, UnstyledButton } from '@mantine/core';
import { IconArrowLeft } from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { IconButton } from '../base/IconButton';
import { Title } from '../base/Title';
import { Text } from '../base/Text';
import { useHeaderTools } from './headerTools';

interface PageBarProperties {
  title: string;
  /**
  Shown as a back arrow when given.
  */
  onBack?: () => void;
  /**
  The pages above this one, outermost first: "Goals" over "Our year". Each
  is a way back to that page.
  */
  crumbs?: readonly { label: string; onOpen: () => void }[];
  /**
  Buttons at the far end. One main action at most.
  */
  actions?: ReactNode;
}

/**
The top of an inner screen: where you are, the way back, and what you can do here.
*/
export function PageBar({ title, onBack, crumbs = [], actions }: PageBarProperties) {
  const tools = useHeaderTools();
  return (
    <Group justify="space-between" align="center" gap="lg">
      <Group gap="md" wrap="nowrap">
        {onBack ? (
          <IconButton kind="quiet" size="lg" label="Back" onClick={onBack}>
            <IconArrowLeft aria-hidden />
          </IconButton>
        ) : null}
        <Stack gap={0}>
          {crumbs.length > 0 ? (
            <Breadcrumbs component="nav" aria-label="You are in" separator="›">
              {crumbs.map((crumb) => (
                <UnstyledButton key={crumb.label} onClick={crumb.onOpen}>
                  <Text size="sm" tone="quiet">
                    {crumb.label}
                  </Text>
                </UnstyledButton>
              ))}
            </Breadcrumbs>
          ) : null}
          <Title order={2}>{title}</Title>
        </Stack>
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
