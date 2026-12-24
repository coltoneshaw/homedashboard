import { Box, Group, MantineProvider, Stack } from '@mantine/core';
import { useState } from 'react';
import { Badge } from '../base/Badge';
import { Button } from '../base/Button';
import { Title } from '../base/Title';
import type { WallPreset } from '../theme/presets';
import { createWallTheme } from '../theme/wallTheme';
import { wallVariables } from '../theme/wallVariables';
import { Lights } from './Lights';
import { Tile } from './Tile';

interface ThemePreviewProperties {
  preset: WallPreset;
  /**
  Which scheme to draw it in, so a parent sees both.
  */
  scheme: 'light' | 'dark';
}

/**
A small wall in a theme: the header's banner and lights, a tile and a button.
It is drawn with the wall's own theme and variables (`createWallTheme`,
`wallVariables`), scoped to this box, so what a parent sees is what the wall
will draw.
*/
export function ThemePreview({ preset, scheme }: ThemePreviewProperties) {
  const [root, setRoot] = useState<HTMLElement | null>(null);
  return (
    <Box
      ref={setRoot}
      data-theme-preview
      // A picture of the wall: nothing in it is a control.
      inert
      aria-hidden
      p="md"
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
          <Stack gap="sm">
            {preset.decoration === 'lights' ? <Lights /> : null}
            <Group gap="sm" align="center">
              <Title order={3}>Wednesday</Title>
              {preset.banner ? (
                <Badge size="lg" color="banner">
                  {preset.banner.greeting}
                </Badge>
              ) : null}
            </Group>
            <Tile label="Today">
              <Group gap="sm">
                <Button>Save</Button>
                <Button kind="quiet">Close</Button>
              </Group>
            </Tile>
          </Stack>
        </MantineProvider>
      ) : null}
    </Box>
  );
}
