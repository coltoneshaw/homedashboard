import type { ReactNode } from 'react';
import { type Scheme, ThemeContext, type WallTheme } from './themeContext';
import { useScheme } from './useScheme';

interface ThemeProviderProperties {
  theme: WallTheme;
  /**
  Light or dark; the device's own choice when left out.
  */
  scheme?: Scheme | undefined;
  children: ReactNode;
}

/**
Makes a theme the active one for the wall below it. `WallCanvas` writes the
theme's colours onto the wall root as CSS variables; `HeaderBanner` and
`TopDecoration` read the rest.
*/
export function ThemeProvider({ theme, scheme, children }: ThemeProviderProperties) {
  const deviceScheme = useScheme();
  return <ThemeContext value={{ theme, scheme: scheme ?? deviceScheme }}>{children}</ThemeContext>;
}
