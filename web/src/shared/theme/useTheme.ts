import { useContext } from 'react';
import { everydayTheme } from './presets';
import { ThemeContext, type ThemeValue } from './themeContext';
import { themeVariables } from './themeVariables';

interface ActiveTheme extends ThemeValue {
  /**
  The CSS variables this theme sets on the wall root.
  */
  variables: Record<`--${string}`, string>;
}

/**
The active theme and scheme. Outside a ThemeProvider (Admin) it is the
everyday theme in the light scheme.
*/
export function useTheme(): ActiveTheme {
  const value = useContext(ThemeContext);
  const theme = value?.theme ?? everydayTheme;
  const scheme = value?.scheme ?? 'light';
  return { theme, scheme, variables: themeVariables(theme, scheme) };
}
