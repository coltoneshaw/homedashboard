import { Box, Group, MantineProvider, Stack } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import { useState } from 'react';
import { Badge } from '../base/Badge';
import { Icon } from '../base/Icon';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import type { WallPreset } from '../theme/presets';
import { createWallTheme } from '../theme/wallTheme';
import { wallVariables } from '../theme/wallVariables';
import { Lights } from './Lights';

interface ThemePreviewProperties {
  preset: WallPreset;
  /**
  Which scheme to draw it in, so a parent sees both.
  */
  scheme: 'light' | 'dark';
}

/**
A small wall in a theme: the header's banner and lights, the family color, a
dark surface and what is on. It is drawn with the wall's own theme and
variables (`createWallTheme`, `wallVariables`), scoped to this box, so what a
parent sees is what the wall will draw. It is a picture: nothing in it is a
control.
*/
export function ThemePreview({ preset, scheme }: ThemePreviewProperties) {
  const [root, setRoot] = useState<HTMLElement | null>(null);
  return (
    <Box
      ref={setRoot}
      data-theme-preview
      inert
      aria-hidden
      p="sm"
      style={{
        background: scheme === 'light' ? preset.ground : 'var(--mantine-color-body)',
        color: 'var(--mantine-color-text)',
      }}
    >
      {root ? (
        <MantineProvider
          theme={createWallTheme(preset)}
          cssVariablesResolver={wallVariables}
          cssVariablesSelector="[data-theme-preview]"
          getRootElement={() => root}
          forceColorScheme={scheme}
          withGlobalClasses={false}
          withStaticClasses={false}
        >
          <Stack gap="xs">
            {preset.decoration === 'lights' ? <Lights /> : null}
            <Group gap="xs" align="center">
              <Title order={4}>Wednesday</Title>
              {preset.banner ? <Badge color="banner">{preset.banner.greeting}</Badge> : null}
            </Group>
            <Group gap="xs" align="center">
              <Badge tone="family">Family</Badge>
              <Icon of={IconCheck} size="sm" tone="active" />
              <Text size="sm">On</Text>
            </Group>
            <Panel kind="contrast" p="xs">
              <Text size="sm">Dark</Text>
            </Panel>
          </Stack>
        </MantineProvider>
      ) : null}
    </Box>
  );
}
