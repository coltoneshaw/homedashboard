import { useMediaQuery } from '@mantine/hooks';
import { useSession } from '@/shared/session/useSession';
import type { Scheme } from './themeContext';

/**
Light or dark for this device: its own setting, or the system's when the
setting is `auto`.
*/
export function useScheme(): Scheme {
  const { colorScheme } = useSession();
  const isSystemDark = useMediaQuery('(prefers-color-scheme: dark)', false, {
    getInitialValueInEffect: false,
  });
  if (colorScheme === 'auto') return isSystemDark ? 'dark' : 'light';
  return colorScheme;
}
