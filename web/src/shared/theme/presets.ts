import type { WallTheme } from './themeContext';

/**
The everyday look, and what the wall falls back to while the active theme is
loading or cannot be read.
*/
export const everydayTheme: WallTheme = {
  key: 'everyday',
  name: 'Everyday',
  ground: '#f2f0fa',
  shadow: '#1d1d27',
  accent: '#ffe37a',
  dark: '#1d1d27',
  bannerBg: null,
  bannerText: '#1d1d27',
  greeting: '',
  decoration: 'none',
  decorationPalette: [],
};
