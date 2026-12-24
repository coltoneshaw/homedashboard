import { useSyncExternalStore } from 'react';

/**
A sign-out on its way that the server has not confirmed. While it is, the
screen is a bare wall: `api` sends only what a wall with nobody signed in
needs (`isOpenWhileLeaving`), so nothing the parent may see can be read
again with the parent's cookie, which the server still honors.
*/
const state = { isLeaving: false };
const listeners = new Set<() => void>();

/**
Says a sign-out is on its way, or that it is over.
*/
export function setLeaving(isLeaving: boolean) {
  if (state.isLeaving === isLeaving) return;
  state.isLeaving = isLeaving;
  for (const listener of listeners) listener();
}

/**
Whether a sign-out is on its way, read once.
*/
export function isLeaving(): boolean {
  return state.isLeaving;
}

/**
Whether a sign-out is on its way, as state a component redraws on.
*/
export function useIsLeaving(): boolean {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => state.isLeaving,
  );
}

/**
What a screen may still ask while a sign-out is on its way: who it is, the
sign-out itself, a new sign-in, and the wall's own look and photos.
*/
const openWhileLeaving: ReadonlySet<string> = new Set([
  'GET /session',
  'DELETE /session/pin',
  'POST /session/pin',
  'POST /session/face',
  'GET /idle/photos',
  'GET /themes',
]);

/**
Whether `route` may be sent now.
*/
export function isOpenWhileLeaving(route: string): boolean {
  return !state.isLeaving || openWhileLeaving.has(route);
}
