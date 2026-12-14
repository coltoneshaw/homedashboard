/**
The session the current test runs as. `renderUi` sets it and `stubApi` answers
`GET /session` with it, so a refetch mid-test cannot quietly turn a parent
back into a bare wall device.
*/
import type { Session } from '@/lib/wire';
import { session } from './wireFixtures';

const state = { current: session() };

export function setStubSession(overrides: Partial<Session> = {}): Session {
  state.current = session(overrides);
  return state.current;
}

export function stubSession(): Session {
  return state.current;
}

export function resetStubSession(): void {
  state.current = session();
}
