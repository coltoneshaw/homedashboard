import { useEffect } from 'react';
import { useSession } from './useSession';

/**
Marks the page `data-wall` while this screen is an enrolled wall: what a design-system part
presses at touch size there (`ds/internal/press.module.css`), whatever its browser says
about its pointer. A laptop signed in is not marked.
*/
export function useWallMark() {
  const isWall = useSession().data?.deviceKind === 'wall';
  useEffect(() => {
    document.documentElement.toggleAttribute('data-wall', isWall);
    return () => {
      document.documentElement.removeAttribute('data-wall');
    };
  }, [isWall]);
}
