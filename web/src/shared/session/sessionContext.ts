import { createContext } from 'react';
import type { Session } from '@/lib/wire';

export interface SessionValue {
  session: Session;
  /**
  Server time minus this browser's time when the session arrived, in
  milliseconds. The client clock adds it, so a kiosk with a wrong clock still
  shows the household's time.
  */
  clockOffsetMs: number;
}

export const SessionContext = createContext<SessionValue | null>(null);
