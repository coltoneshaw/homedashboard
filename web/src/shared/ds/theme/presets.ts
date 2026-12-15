import type { MantineColorsTuple } from '@mantine/core';
import { berry, ink, pine, sun } from './tokens';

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
  decoration: 'none',
};

const christmas: WallPreset = {
  key: 'christmas',
  name: 'Christmas',
  ground: pine[0],
  primary: pine,
  accent: sun,
  banner: { fill: berry, greeting: 'Merry Christmas' },
  decoration: 'lights',
};

export const presets: readonly WallPreset[] = [everyday, christmas];
