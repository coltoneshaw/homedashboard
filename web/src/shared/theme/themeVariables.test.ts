import { describe, expect, it } from 'vitest';
import { everydayTheme } from './presets';
import type { WallTheme } from './themeContext';
import { themeVariables } from './themeVariables';

const valentines: WallTheme = {
  ...everydayTheme,
  key: 'valentines',
  ground: '#fff0f5',
  shadow: '#c2255c',
  accent: '#ffd0e1',
  dark: '#a61e4d',
  bannerBg: '#ff8fb1',
  bannerText: '#1d1d27',
};

describe('themeVariables', () => {
  it('sets the everyday colours in the light scheme, with no banner', () => {
    expect(themeVariables(everydayTheme, 'light')).toEqual({
      '--hd-ground': '#f2f0fa',
      '--hd-shadow': '#1d1d27',
      '--hd-accent': '#ffe37a',
      '--hd-dark': '#1d1d27',
      '--hd-on-dark': '#ffffff',
      '--hd-banner-text': '#1d1d27',
    });
  });

  it("sets a theme's own colours and its banner", () => {
    expect(themeVariables(valentines, 'light')).toEqual({
      '--hd-ground': '#fff0f5',
      '--hd-shadow': '#c2255c',
      '--hd-accent': '#ffd0e1',
      '--hd-dark': '#a61e4d',
      '--hd-on-dark': '#ffffff',
      '--hd-banner-bg': '#ff8fb1',
      '--hd-banner-text': '#1d1d27',
    });
  });

  it('keeps the dark ground and swaps the everyday ink for black in the dark scheme', () => {
    const variables = themeVariables(everydayTheme, 'dark');
    expect(variables['--hd-ground']).toBeUndefined();
    expect(variables['--hd-shadow']).toBe('#000000');
    expect(variables['--hd-dark']).toBe('#0c0c11');
    expect(variables['--hd-accent']).toBe('#ffe37a');
  });

  it("keeps a theme's own shadow and dark fill in the dark scheme", () => {
    const variables = themeVariables(valentines, 'dark');
    expect(variables['--hd-shadow']).toBe('#c2255c');
    expect(variables['--hd-dark']).toBe('#a61e4d');
  });
});
