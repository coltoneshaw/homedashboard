import { useState } from 'react';
import type { ReactNode } from 'react';
import { ParentGate } from './ParentGate';
import { useSession } from './useSession';

/**
Runs something only a grown-up does. On an enrolled wall nobody has
unlocked it first asks for a parent's PIN, then runs
it. A screen a parent is already on, a screen with no server, and one that
was never enrolled run it at once: the server is what refuses anyone else.

`gate` is the dialog; draw it once beside whatever calls `ask`.
*/
export function useAskParent(purpose: string): {
  ask: (run: () => void) => void;
  isLocked: boolean;
  gate: ReactNode;
} {
  const session = useSession();
  const [waiting, setWaiting] = useState<{ run: () => void }>();
  const isLocked = session.data?.authenticated === true && !session.data.canAdmin;
  return {
    isLocked,
    ask: (run) => {
      if (isLocked) setWaiting({ run });
      else run();
    },
    gate: (
      <ParentGate
        purpose={purpose}
        isOpen={waiting !== undefined}
        onClose={() => {
          setWaiting(undefined);
        }}
        onUnlocked={() => {
          setWaiting(undefined);
          waiting?.run();
        }}
      />
    ),
  };
}
