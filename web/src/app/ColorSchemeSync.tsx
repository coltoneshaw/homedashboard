import { useMantineColorScheme } from '@mantine/core';
import { useEffect } from 'react';
import { useSession } from '@/shared/session/useSession';

/**
Keeps Mantine's colour scheme on the device's own setting, so Admin and the
few Mantine parts on the wall follow the same light or dark as the wall.
Draws nothing.
*/
export function ColorSchemeSync() {
  const { colorScheme } = useSession();
  const { setColorScheme } = useMantineColorScheme();
  useEffect(() => {
    setColorScheme(colorScheme);
  }, [colorScheme, setColorScheme]);
  return null;
}
