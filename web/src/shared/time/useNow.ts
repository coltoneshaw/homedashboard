import { useCallback, useMemo, useSyncExternalStore } from 'react';
import { useSessionValue } from '@/shared/session/useSession';

/**
The current time by the household's clock, not this browser's: `Date.now()`
plus the offset to the server's time. It changes every `intervalMs` (a minute
for a clock face, a second for a countdown), on the boundary, and never when
the server's clock is frozen.

Components use this instead of `new Date()` or `Date.now()`, so a render is
the same whenever it happens and a fixed clock fixes every screen.
*/
export function useNow(intervalMs = 60_000): Date {
  const { session, clockOffsetMs } = useSessionValue();
  const frozenAt = session.clockFrozen ? Date.parse(session.serverTime) : undefined;
  const isFrozen = frozenAt !== undefined;

  // Stable across renders so the store is not resubscribed on each one.
  const subscribe = useCallback(
    (notify: () => void) => {
      if (isFrozen) return () => undefined;
      // Wake often and let the snapshot decide: a minute clock then turns over
      // on the minute, not a minute after whenever it happened to mount.
      const timer = setInterval(notify, Math.min(intervalMs, 1000));
      return () => {
        clearInterval(timer);
      };
    },
    [isFrozen, intervalMs],
  );
  const at = useSyncExternalStore(
    subscribe,
    () => frozenAt ?? Math.floor((Date.now() + clockOffsetMs) / intervalMs) * intervalMs,
  );
  return useMemo(() => new Date(at), [at]);
}
