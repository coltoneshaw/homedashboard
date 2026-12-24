import { IconKey, IconUserCheck } from '@tabler/icons-react';
import { IconButton } from '@/shared/ds';
import { useAskParent } from './useAskParent';
import { useFamily } from './useFamily';
import { useLeave } from './useScreenLock';
import { useSession } from './useSession';

/**
The way a parent says they are here, at the top of every wall screen. What
is for the parents alone (a page, a category) is not on a screen nobody is
signed in at, and nothing on it says there is more: a parent taps this and
their PIN, and the screen is theirs, with everything on it, until they tap
Done in the dock or leave it alone for a while. Once they are in, this is not
drawn: Done beside their name is the one way out. It stays, as a sign out,
only while the family cannot be read and the dock has no name to put Done by.
Only an enrolled screen has it: someone signed in on their own phone is
already who they are.
*/
export function ParentButton() {
  const session = useSession();
  const parent = useAskParent();
  const leave = useLeave();
  const { people } = useFamily();
  const here = session.data;
  if (here?.deviceId === undefined || (here.kind !== 'device' && here.kind !== 'pin')) return null;
  const isIn = here.kind === 'pin' && here.canAdmin;
  // A parent the dock draws has Done beside their name: that is the one way out.
  if (isIn && people.some((person) => person.id === here.personId)) return null;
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
