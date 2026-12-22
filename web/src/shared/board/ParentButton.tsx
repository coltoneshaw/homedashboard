import { IconKey, IconUserCheck } from '@tabler/icons-react';
import { IconButton } from '@/shared/ds';
import { useAskParent } from './useAskParent';
import { useLeave } from './useScreenLock';
import { useSession, useSessionEnds } from './useSession';

/**
The way a parent says they are here, at the top of every wall screen. What
is for the parents alone (a page, a category) is not on a screen nobody is
signed in at, and nothing on it says there is more: a parent taps this and
their PIN, and the screen is theirs, with everything on it, until they tap
it again or leave it alone for a while. Only an enrolled screen has it:
someone signed in on their own phone is already who they are.
*/
export function ParentButton() {
  const session = useSession();
  useSessionEnds();
  const parent = useAskParent('see what is for the parents');
  const leave = useLeave();
  const here = session.data;
  if (here?.deviceId === undefined || (here.kind !== 'device' && here.kind !== 'pin')) return null;
  const isIn = here.kind === 'pin' && here.canAdmin;
  return (
    <>
      <IconButton
        kind="soft"
        size="md"
        isActive={isIn}
        label={isIn ? 'A parent is signed in. Sign out' : "A parent's PIN"}
        icon={isIn ? IconUserCheck : IconKey}
        onClick={() => {
          if (isIn) void leave();
          else parent.ask(() => undefined);
        }}
      />
      {parent.gate}
    </>
  );
}
