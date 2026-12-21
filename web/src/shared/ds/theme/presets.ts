import { DEFAULT_THEME } from '@mantine/core';
import type { MantineColorsTuple } from '@mantine/core';
import {
  berry,
  blush,
  cauldron,
  grass,
  ink,
  moss,
  pine,
  plum,
  pumpkin,
  rose,
  spruce,
  sun,
  tangerine,
  violet,
} from './tokens';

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

const valentines: WallPreset = {
  key: 'valentines',
  name: 'Valentine’s',
  ground: '#fff0f6',
  primary: plum,
  accent: blush,
  active: spruce,
  banner: { fill: rose, greeting: 'Happy Valentine’s Day' },
  decoration: 'none',
};

const easter: WallPreset = {
  key: 'easter',
  name: 'Easter',
  ground: '#f4fbe6',
  primary: moss,
  accent: grass,
  active: spruce,
  banner: { fill: violet, greeting: 'Happy Easter' },
  decoration: 'none',
};

const halloween: WallPreset = {
  key: 'halloween',
  name: 'Halloween',
  ground: '#fff4e6',
  primary: cauldron,
  accent: tangerine,
  active: spruce,
  banner: { fill: pumpkin, greeting: 'Happy Halloween' },
  decoration: 'none',
};

const birthday: WallPreset = {
  key: 'birthday',
  name: 'Birthday',
  ground: '#f3efff',
  primary: ink,
  accent: sun,
  active: spruce,
  banner: { fill: violet, greeting: 'Happy Birthday' },
  decoration: 'none',
};

/**
Every theme the wall can be drawn with, Everyday first. The server names
them by key (internal/themes), and a test there holds the two lists equal.
*/
export const presets: readonly WallPreset[] = [
  everyday,
  christmas,
  valentines,
  easter,
  halloween,
  birthday,
];

/**
The preset for a key. A key this build cannot draw, or none, is Everyday:
the wall always has a theme.
*/
export function presetOf(key: string | undefined): WallPreset {
  return presets.find((preset) => preset.key === key) ?? everyday;
}
