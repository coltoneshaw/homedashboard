import { useSyncExternalStore } from 'react';

/**
A phone is a window narrower than the design system's tablet break (48em).
*/
const PHONE = '(max-width: 47.99em)';

function subscribe(onChange: () => void) {
  const query = matchMedia(PHONE);
  query.addEventListener('change', onChange);
  return () => {
    query.removeEventListener('change', onChange);
  };
}

/**
Whether the window is a phone's. A phone never shows the idle wall: it keeps
its own screen lock.
*/
export function useIsPhone(): boolean {
  return useSyncExternalStore(
    subscribe,
    () => matchMedia(PHONE).matches,
    () => false,
  );
}
