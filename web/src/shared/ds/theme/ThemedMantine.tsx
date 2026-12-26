import './wallSurface.css';
import { MantineProvider } from '@mantine/core';
import { Notifications } from '@mantine/notifications';
import type { ReactNode } from 'react';
import { adminTheme } from './adminTheme';
import { framedParameter } from './framedParameter';
import type { WallPreset } from './presets';
import { createWallTheme } from './wallTheme';
import { wallVariables } from './wallVariables';

interface ThemedMantineProperties {
  /**
  The wall preset to draw with, or 'admin' for the plain Admin look.
  */
  surface: WallPreset | 'admin';
  children: ReactNode;
}

/**
The app's one MantineProvider. The wall and Admin are two themes of the same
engine, chosen by surface; a preset is the wall theme built from other tuples.
Under the test runner Mantine's test mode is on, so dialogs open without
animating and a test sees them at once.
*/
export function ThemedMantine({ surface, children }: ThemedMantineProperties) {
  const asked = framedParameter('scheme');
  const forced = asked === 'dark' || asked === 'light' ? asked : undefined;
  const theme = surface === 'admin' ? adminTheme : createWallTheme(surface);
  return (
    <MantineProvider
      theme={theme}
      cssVariablesResolver={wallVariables}
      defaultColorScheme="auto"
      {...(forced ? { forceColorScheme: forced } : {})}
      env={import.meta.env.MODE === 'test' ? 'test' : 'default'}
    >
      <Notifications position="top-right" />
      {children}
    </MantineProvider>
  );
}
