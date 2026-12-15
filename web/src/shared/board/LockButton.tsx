import { ActionIcon } from '@mantine/core';
import { IconLock, IconLockOpen } from '@tabler/icons-react';
import { useAskParent } from './useAskParent';
import { useScreenLock } from './useScreenLock';

/**
Kid lock, at the top of every wall screen. Tapped, it asks for a parent's
PIN and locks the screen: everything still shows, and any change asks for a
parent's PIN. It stays locked until it is tapped again and a parent's PIN is
tapped again. A screen that is not enrolled has no lock and no button.
*/
export function LockButton() {
  const { isLocked, canLock, change } = useScreenLock();
  const parent = useAskParent(isLocked ? 'unlock this screen' : 'lock this screen');
  if (!canLock) return null;
  return (
    <>
      <ActionIcon
        variant={isLocked ? 'filled' : 'subtle'}
        size="md"
        aria-pressed={isLocked}
        aria-label={isLocked ? 'Locked. Unlock this screen' : 'Lock this screen'}
        disabled={change.isPending}
        onClick={() => {
          parent.ask(() => {
            change.mutate(!isLocked);
          });
        }}
      >
        {isLocked ? <IconLock aria-hidden /> : <IconLockOpen aria-hidden />}
      </ActionIcon>
      {parent.gate}
    </>
  );
}
