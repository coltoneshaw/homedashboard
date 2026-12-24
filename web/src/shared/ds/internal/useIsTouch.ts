import { useMediaQuery } from '@mantine/hooks';
import { useSyncExternalStore } from 'react';

const WALL = 'data-wall';

function watchWall(onChange: () => void) {
  const watcher = new MutationObserver(onChange);
  watcher.observe(document.documentElement, { attributes: true, attributeFilter: [WALL] });
  return () => {
    watcher.disconnect();
  };
}

const isWall = () => document.documentElement.hasAttribute(WALL);

/**
Whether a finger is what presses here: a touch screen, or an enrolled wall
whatever its browser says about its pointer. The same two cases the CSS
(`press.module.css`) answers; this is for a part that draws different
controls rather than bigger ones.
*/
export function useIsTouch(): boolean {
  const isCoarse = useMediaQuery('(pointer: coarse)', false);
  const isOnWall = useSyncExternalStore(watchWall, isWall, () => false);
  return isCoarse || isOnWall;
}
