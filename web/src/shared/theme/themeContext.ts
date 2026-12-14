import { createContext } from 'react';

/**
A theme as the wall shell needs it. The shell does not depend on the themes
feature's wire types: `features/themes/useActiveTheme` maps onto this.
*/
export interface WallTheme {
  key: string;
  name: string;
  /**
  The page background (light scheme only).
  */
  ground: string;
  /**
  The hard offset shadow under every block.
  */
  shadow: string;
  /**
  Every accent fill: the family colour on an everyday day.
  */
  accent: string;
  /**
  Every dark fill, check circles included.
  */
  dark: string;
  /**
  The header banner's fill; null means a plain header.
  */
  bannerBg: string | null;
  bannerText: string;
  /**
  Shown in the header in place of the status text; empty means none.
  */
  greeting: string;
  decoration: 'none' | 'lights' | 'hearts' | 'eggs' | 'bunting';
  /**
  Fills for the decoration; empty means the people's colours, then the accent.
  */
  decorationPalette: string[];
}

export type Scheme = 'light' | 'dark';

export interface ThemeValue {
  theme: WallTheme;
  scheme: Scheme;
}

export const ThemeContext = createContext<ThemeValue | null>(null);
