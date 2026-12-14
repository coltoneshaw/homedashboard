import type { Scheme, WallTheme } from './themeContext';

const INK = '#1d1d27';

/**
The CSS variables a theme sets on the wall root, over the defaults in
tokens.css. Person colours, coral, the now line, white surfaces and lanes are
not here: no theme may change them.

In the dark scheme the ground stays dark whatever the theme says, and a theme
whose shadow or dark fill is the everyday ink gets a black that still reads
against a dark ground.
*/
export function themeVariables(theme: WallTheme, scheme: Scheme): Record<`--${string}`, string> {
  const isDark = scheme === 'dark';
  const variables: Record<`--${string}`, string> = {
    '--hd-accent': theme.accent,
    '--hd-shadow': isDark && theme.shadow === INK ? '#000000' : theme.shadow,
    '--hd-dark': isDark && theme.dark === INK ? '#0c0c11' : theme.dark,
    '--hd-on-dark': '#ffffff',
    '--hd-banner-text': theme.bannerText,
  };
  if (!isDark) variables['--hd-ground'] = theme.ground;
  if (theme.bannerBg !== null) variables['--hd-banner-bg'] = theme.bannerBg;
  return variables;
}
