import { useContext, useEffect, useRef } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { lastActivityAt, onActivity } from '@/lib/activity';
import { ReadAloudContext } from '@/shared/read/readAloudContext';
import { type IdleActions, idleActions, idleDevice } from './idleRules';
import { useEndPinSession } from './useEndPinSession';
import { useSession } from './useSession';

const NOTHING_DUE: IdleActions = { readAloudOff: false, endPin: false, goHome: false };

/**
Applies the idle table (idleRules.ts) to this page: turns Read to me off, ends
the PIN session and goes back to the family view when each is due. Mounted by
both layouts. The timers run in the page; nothing here depends on polling.
*/
export function useIdleReturn(): void {
  const session = useSession();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const readAloud = useContext(ReadAloudContext);
  const { mutate: endPin } = useEndPinSession();
  const done = useRef<IdleActions>(NOTHING_DUE);

  const device = idleDevice(session);
  const { idleSeconds, pinIdleSeconds, kind } = session;
  const turnReadAloudOff = readAloud?.turnOff;

  useEffect(() => {
    const check = () => {
      const due = idleActions({
        pathname,
        device,
        idleSeconds,
        pinIdleSeconds,
        elapsedSeconds: (Date.now() - lastActivityAt()) / 1000,
      });
      const before = done.current;
      done.current = due;
      if (due.readAloudOff && !before.readAloudOff) turnReadAloudOff?.();
      if (kind === 'pin' && due.endPin && !before.endPin) endPin();
      if (due.goHome && !before.goHome) void navigate('/');
    };
    const stopListening = onActivity(() => {
      done.current = NOTHING_DUE;
    });
    const timer = setInterval(check, 1000);
    return () => {
      stopListening();
      clearInterval(timer);
    };
  }, [pathname, device, idleSeconds, pinIdleSeconds, kind, turnReadAloudOff, endPin, navigate]);
}
