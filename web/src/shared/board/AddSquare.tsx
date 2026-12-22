import { Stack } from '@mantine/core';
import { IconPlus } from '@tabler/icons-react';
import { Icon, Panel, pick, Text } from '@/shared/ds';
import classes from './AddSquare.module.css';
import { useSession } from './useSession';

/**
The board's own "Add a widget": one dashed cell after the last tile that
opens the gallery, there to make it plain that the board can be changed.
The board draws it only for someone who may arrange it; on a kid-locked
screen, or before the screen knows whether it is locked, it is not drawn at
all and leaves no gap. It is never a tile: it
is not stored, moved or counted.
*/
export function AddSquare({ onOpen }: { onOpen: () => void }) {
  const session = useSession();
  // What `useScreenLock().isLocked` reads, and not drawn while it is still being asked.
  if (session.isPending || session.data?.isLocked === true) return null;
  return (
    <Panel
      component="button"
      type="button"
      kind="dashed"
      aria-label="Add a widget"
      className={pick(classes, 'square')}
      onClick={onOpen}
    >
      <Stack align="center" justify="center" gap="xs" h="100%">
        <Icon of={IconPlus} size="lg" tone="quiet" />
        <Text tone="quiet">Add a widget</Text>
      </Stack>
    </Panel>
  );
}
