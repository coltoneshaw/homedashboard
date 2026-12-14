import { everydayTheme } from '@/shared/theme/presets';
import type { WallTheme } from '@/shared/theme/themeContext';

/**
The theme the wall wears right now. It never suspends and never throws: while
the answer is loading, or when it cannot be read, it is the Everyday preset.

A stub until the themes package replaces the body with its query; the
signature stays.
*/
export function useActiveTheme(): WallTheme {
  return everydayTheme;
}
