import { useContext } from 'react';
import type { Session } from '@/lib/wire';
import { SessionContext, type SessionValue } from './sessionContext';

/**
The session with its clock offset. Most callers want `useSession`.
*/
export function useSessionValue(): SessionValue {
  const value = useContext(SessionContext);
  if (value === null) throw new Error('useSession needs a SessionProvider above it');
  return value;
}

/**
Who is using this screen and what they may do. Always there: the provider
draws nothing below it until the server has answered.
*/
export function useSession(): Session {
  return useSessionValue().session;
}
