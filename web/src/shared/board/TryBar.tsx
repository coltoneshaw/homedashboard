import { Group } from '@mantine/core';
import { Button, Text } from '@/shared/ds';
import { tryTheme, useTriedTheme } from './triedTheme';

/**
The bar over a screen that is trying a theme: it says which one and gives
the way back. It draws nothing when no theme is being tried.
*/
export function TryBar() {
  const tried = useTriedTheme();
  if (!tried) return null;
  return (
    <Group justify="center" gap="sm" role="status">
      <Text size="sm">{`Trying ${tried.name} on this screen only`}</Text>
      <Button
        size="compact-sm"
        kind="soft"
        onClick={() => {
          tryTheme(undefined);
        }}
      >
        Back to my theme
      </Button>
    </Group>
  );
}
