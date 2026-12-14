import { useSyncExternalStore } from 'react';

function subscribe(notify: () => void): () => void {
  addEventListener('resize', notify);
  return () => {
    removeEventListener('resize', notify);
  };
}

/**
The window's size, right on the first render (no flash at the wrong scale) and
again on every resize.
*/
export function useViewport(): { width: number; height: number } {
  const width = useSyncExternalStore(subscribe, () => innerWidth);
  const height = useSyncExternalStore(subscribe, () => innerHeight);
  return { width, height };
}
