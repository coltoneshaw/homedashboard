import { use, useEffect, useState } from 'react';
import { useNavigate } from 'react-router';
import { StayContext, useIdle } from '../useIdle';
import { useSession } from '../useSession';
import { useIsPhone } from '../useIsPhone';
import { IdleScreen } from './IdleScreen';
import { useIdleAlbum } from './useIdleAlbum';

/**
The wall when nobody is using it. Mounted once by `Screen`. After the
screen's idle seconds (the same wait that forgets who is here) it draws the
photo collage over everything. The first touch or key only wakes it: the
screen underneath is the one the wall was on, and the touch is not also
given to whatever was under it. A phone never shows it.
*/
export function IdleHost() {
  const session = useSession().data;
  const stay = use(StayContext);
  const isPhone = useIsPhone();
  const [isIdle, setIsIdle] = useState(false);
  const seconds = stay === 'long' ? session?.pinIdleSeconds : session?.idleSeconds;
  const waits = !isPhone && session?.authenticated === true ? (seconds ?? 0) : 0;
  // Not idle where there is no idle screen (a phone): widening the window again
  // does not bring the wall back at once.
  if (waits === 0 && isIdle) setIsIdle(false);
  useIdle(waits, () => {
    setIsIdle(true);
  });
  const navigate = useNavigate();

  const isShown = isIdle && waits > 0;
  const album = useIdleAlbum(isShown);
  useEffect(() => {
    if (!isShown) return;
    const wake = (event: KeyboardEvent) => {
      event.preventDefault();
      event.stopPropagation();
      // Space and Enter press their button when the key comes up: that is
      // the wake's too, and does not reach what is under the wall.
      document.addEventListener('keyup', swallow, { capture: true, once: true });
      setIsIdle(false);
    };
    const swallow = (event: KeyboardEvent) => {
      event.preventDefault();
      event.stopPropagation();
    };
    document.addEventListener('keydown', wake, { capture: true });
    return () => {
      document.removeEventListener('keydown', wake, { capture: true });
    };
  }, [isShown]);

  if (!isShown) return null;
  return (
    <IdleScreen
      album={album}
      canConnect={session?.canAdmin === true}
      onWake={() => {
        setIsIdle(false);
      }}
      onConnect={() => {
        void navigate('/admin/integrations');
      }}
    />
  );
}
