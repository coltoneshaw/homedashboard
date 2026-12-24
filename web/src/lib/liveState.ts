import { useSyncExternalStore } from 'react';

/**
When the screen last stopped hearing the server's event stream, in
milliseconds on this screen's clock, or nothing while it is hearing it. Only
`useLiveUpdates` writes it; `useStaleFor` reads it. A held value and a set of
listeners, because the stream lives in an effect and the reader in a render.
*/
const held: { downSince: number | undefined } = { downSince: undefined };
const listeners = new Set<() => void>();

function tell() {
  for (const listener of listeners) listener();
}

/**
The stream went quiet or dropped at `at`. Kept from the first time it is said
until the stream is heard again, so a retry that fails again does not move it.
*/
export function markStreamDown(at: number) {
  if (held.downSince !== undefined) return;
  held.downSince = at;
  tell();
}

/**
The stream was heard: a hello, a change or a ping.
*/
export function markStreamUp() {
  if (held.downSince === undefined) return;
  held.downSince = undefined;
  tell();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
When the stream was lost, or nothing while it is heard.
*/
export function useStreamDownSince(): number | undefined {
  return useSyncExternalStore(
    subscribe,
    () => held.downSince,
    () => undefined,
  );
}
