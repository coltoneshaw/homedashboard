import type { DefaultMantineColor, MantineColorsTuple } from '@mantine/core';
import type { WallPreset } from './presets';

type WallColor =
  | 'ink'
  | 'chalk'
  | 'brand'
  | 'sun'
  | 'coral'
  | 'banner'
  | 'primary'
  | DefaultMantineColor;

declare module '@mantine/core' {
  export interface MantineThemeColorsOverride {
    colors: Record<WallColor, MantineColorsTuple>;
  }

  export interface MantineThemeOther {
    /**
    Present on the wall theme only; Admin has no preset.
    */
    preset?: WallPreset;
  }

  // eslint-disable-next-line unicorn/name-replacements -- augments Mantine's own interface, whose name is fixed
  export interface PaperProps {
    variant?:
      | 'surface'
      | 'accent'
      | 'contrast'
      | 'night'
      | 'glass'
      | 'fill'
      | 'lane'
      | 'dashed'
      | 'group';
  }

  // eslint-disable-next-line unicorn/name-replacements -- augments Mantine's own interface, whose name is fixed
  export interface TextProps {
    variant?: 'text' | 'gradient' | 'label';
  }
}
