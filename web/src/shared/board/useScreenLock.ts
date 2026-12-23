import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { api } from '@/lib/api';
import { holdLock } from '@/lib/lock';
import { qk } from '@/lib/queryKeys';
import type { Finish } from '@/lib/lock';
import { startLeaving } from './leaving';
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
Signs whoever is on the screen out, for sure (`startLeaving`): the screen
is a bare wall at once, and the sign-out is asked again until the server
confirms it or says nobody is signed in.
*/
export function useLeaveForSure() {
  const client = useQueryClient();
  return () => startLeaving(client);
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
