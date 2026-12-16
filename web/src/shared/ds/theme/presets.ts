import { DEFAULT_THEME } from '@mantine/core';
import type { MantineColorsTuple } from '@mantine/core';
import { berry, ink, pine, spruce, sun } from './tokens';

/**
A theme preset swaps the header banner, the colour scheme and the top
decoration [DEV-14]. It never changes layout, sizes or a person's colour.
*/
export interface WallPreset {
  key: string;
  name: string;
  /**
  Page background in the light scheme.
  */
  ground: string;
  /**
  Dark surfaces, filled buttons and the hard shadow.
  */
  primary: MantineColorsTuple;
  /**
  The family colour.
  */
  accent: MantineColorsTuple;
  /**
  What is on, picked, or being used: an icon, the pad under it. Never a
  person's colour, and never the colour of the words.
  */
  active: MantineColorsTuple;
  /**
  The header banner, when the preset has one.
  */
  banner?: { fill: MantineColorsTuple; greeting: string };
  decoration: 'none' | 'lights';
}

export const everyday: WallPreset = {
  key: 'everyday',
  name: 'Everyday',
  ground: ink[0],
  primary: ink,
  accent: sun,
  active: DEFAULT_THEME.colors.indigo,
  decoration: 'none',
};

const christmas: WallPreset = {
  key: 'christmas',
  name: 'Christmas',
  ground: pine[0],
  primary: pine,
  accent: sun,
  // Not the banner's red: on the wall that reads as urgent, or as remove.
  active: spruce,
  banner: { fill: berry, greeting: 'Merry Christmas' },
  decoration: 'lights',
};

/**
Every theme the wall can be drawn with, Everyday first. The server names
them by key (internal/themes), and a test there holds the two lists equal.
*/
export const presets: readonly WallPreset[] = [everyday, christmas];

/**
The preset for a key. A key this build cannot draw, or none, is Everyday:
the wall always has a theme.
*/
export function presetOf(key: string | undefined): WallPreset {
  return presets.find((preset) => preset.key === key) ?? everyday;
}
