import { DEFAULT_THEME } from '@mantine/core';
import type { MantineColorsTuple } from '@mantine/core';
import { berry, ink, pine, spruce, sun, surfaces } from './tokens';

/**
A theme preset swaps the header banner, the color scheme and the top
decoration [DEV-14]. It never changes layout, sizes or a person's color.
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
  The family color.
  */
  accent: MantineColorsTuple;
  /**
  What is on, picked, or being used: an icon, the pad under it. Never a
  person's color, and never the color of the words.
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

function channel(hex: string, at: number): number {
  return Number.parseInt(hex.slice(at, at + 2), 16);
}

/**
One #rrggbb color laid over another at a strength from 0 to 1.
*/
function over(top: string, under: string, strength: number): string {
  return `#${[1, 3, 5]
    .map((at) =>
      Math.round(channel(top, at) * strength + channel(under, at) * (1 - strength))
        .toString(16)
        .padStart(2, '0'),
    )
    .join('')}`;
}

/**
The pale band a date that matters sits in (a birthday, a holiday, an
all-day event): the palest of the family color on a light page, a faint
tint of it on the dark surface.
*/
export function dateBandOf(preset: WallPreset): { light: string; dark: string } {
  return {
    light: preset.accent[0],
    dark: over(preset.accent[6], surfaces.dark.surface, 0.2),
  };
}
