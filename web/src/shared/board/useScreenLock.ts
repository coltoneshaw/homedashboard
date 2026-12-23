import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { api } from '@/lib/api';
import { holdLock } from '@/lib/lock';
import { qk } from '@/lib/queryKeys';
import type { Finish } from '@/lib/lock';
import { setLeaving } from './leaving';
import { forgetWhatAParentWasSent, useSession } from './useSession';

/**
Signs whoever tapped their PIN out again, and fetches everything again as
the screen itself. A PIN on the wall is for one thing; this is the end of it.
*/
export function useLeave() {
  const client = useQueryClient();
  return async () => {
    await api('DELETE /session/pin');
    // Who the screen is now comes first: what may be done on it hangs on that.
    client.setQueryData(qk.session.all(), await api('GET /session'));
    await forgetWhatAParentWasSent(client);
  };
}

/**
How often a sign-out that did not get through is tried again, and how many
times: about ten minutes, past which the server's own limits have ended it.
*/
export const leaveAgainMs = 15_000;
const leaveTries = 40;

/**
Who the screen is, as the server says now; nothing when it cannot be asked.
*/
async function sessionNow() {
  try {
    return await api('GET /session');
  } catch {
    return undefined;
  }
}

/**
Signs whoever is on the screen out and keeps at it: a sign-out the server did
not get (a wall on poor Wi-Fi) is asked again every `leaveAgainMs`, until it
goes through or the server says nobody is signed in any more. It does not
stop when the page that asked goes away, so a wall that idles out of Admin
still ends the parent's session behind its photos.
*/
export function useLeaveForSure() {
  const client = useQueryClient();
  const leave = useLeave();
  return async () => {
    for (let tries = 0; tries < leaveTries; tries += 1) {
      try {
        await leave();
        setLeaving(false);
        return;
      } catch {
        // Not through: until it is, the screen is nobody's. What the parent
        // was sent goes at once, and a wall keeps its photos up.
        setLeaving(true);
        await forgetWhatAParentWasSent(client);
        // Who the screen is now, if the server can say: a session already
        // ended needs no sign-out.
        const now = await sessionNow();
        if (now) {
          client.setQueryData(qk.session.all(), now);
          if (now.kind !== 'pin') {
            setLeaving(false);
            return;
          }
        }
      }
      await new Promise((resolve) => setTimeout(resolve, leaveAgainMs));
    }
    // Still not through after all of that: the screen stays nobody's until the
    // server's own limits end the session.
  };
}

/**
Kid lock for this screen: whether it is locked, whether it can be (only an
enrolled screen has a lock), and locking or unlocking it. Either needs a
parent, and leaves nobody signed in afterwards.
*/
export function useScreenLock() {
  const session = useSession();
  const leave = useLeave();
  const change = useMutation({
    mutationFn: async (isLocked: boolean) => {
      await api('PUT /session/lock', { body: { isLocked } });
      await leave();
    },
  });
  return {
    isLocked: session.data?.isLocked === true,
    canLock: session.data?.deviceId !== undefined,
    // Locked against whoever is here: a parent who has tapped in is let through.
    isHeld: session.data?.isLocked === true && !session.data.canAdmin,
    change,
  };
}

/**
Holds the lock for the layers below the screens for as long as the component
using it is drawn, and turns their question into state a component can
draw: `isAsking` while a change is waiting for a PIN, and `answer` to say
how it ended. A question still open when the component goes away is
answered "nobody", so no change is left waiting for ever.
*/
export function useHoldLock(isHeld: boolean) {
  const [isAsking, setIsAsking] = useState(false);
  const waiting = useRef<(finish: Finish | undefined) => void>(undefined);
  useEffect(() => {
    holdLock(
      isHeld,
      () =>
        new Promise((resolve) => {
          waiting.current = resolve;
          setIsAsking(true);
        }),
    );
    return () => {
      holdLock();
      waiting.current?.(undefined);
      waiting.current = undefined;
    };
  }, [isHeld]);
  return {
    isAsking,
    answer: (finish: Finish | undefined) => {
      waiting.current?.(finish);
      waiting.current = undefined;
      setIsAsking(false);
    },
  };
}
