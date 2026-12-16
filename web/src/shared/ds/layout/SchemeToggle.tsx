import { useComputedColorScheme, useMantineColorScheme } from '@mantine/core';
import { useColorScheme } from '@mantine/hooks';
import { IconMoon, IconSun } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { IconButton } from '../base/IconButton';

/**
A quiet sun or moon that flips the screen between light and dark. It shows
what tapping it will give you: the moon by day, the sun by night.

Left alone, the screen follows the device. A tap overrides that, and tapping
back to what the device wants hands control back, so it keeps switching by
itself afterwards.
*/
export function SchemeToggle() {
  const { setColorScheme, clearColorScheme } = useMantineColorScheme();
  const deviceScheme = useColorScheme();
  const scheme = useComputedColorScheme('light');
  const next = scheme === 'dark' ? 'light' : 'dark';
  return (
    <IconButton
      kind="soft"
      size="md"
      label={next === 'dark' ? 'Switch to dark' : 'Switch to light'}
      onClick={() => {
        if (next === deviceScheme) clearColorScheme();
        else setColorScheme(next);
      }}
    >
      {next === 'dark' ? <Icon of={IconMoon} /> : <Icon of={IconSun} />}
    </IconButton>
  );
}
