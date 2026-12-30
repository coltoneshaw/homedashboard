/**
Query keys. A key starts with its root, and the root is also the live-update
topic: a write on the server names the roots it makes stale (`kit.Tells`),
`useChange` reads them again on the screen that made the change, and the
event stream does the same on every other screen. So "what does this change
invalidate" is answered on the server, once.

The platform's roots are `qk`, below. A module's root is its own id, and it
makes its keys in its own folder:

    const keys = keysFor('plants');
    useQuery({ queryKey: keys.list(), queryFn: () => api('GET /plants') });

Nothing in a module appends to this file.
*/
export function keysFor<R extends string>(root: R) {
  return {
    all: () => [root] as const,
    list: (parameters: Record<string, string | number> = {}) => [root, 'list', parameters] as const,
    detail: (id: number | string) => [root, 'detail', id] as const,
    sub: (name: string, parameters: Record<string, string | number> = {}) =>
      [root, name, parameters] as const,
  };
}

/**
The roots of what the platform itself serves: who is here, the family, the
boards, the switches, the notices, the theme.
*/
export const qk = {
  health: keysFor('health'),
  session: keysFor('session'),
  settings: keysFor('settings'),
  people: keysFor('people'),
  devices: keysFor('devices'),
  tokens: keysFor('tokens'),
  integrations: keysFor('integrations'),
  logs: keysFor('logs'),
  // A person's log: what happened for them (GET /log).
  log: keysFor('log'),
  themes: keysFor('themes'),
  dashboard: keysFor('dashboard'),
  idle: keysFor('idle'),
  modules: keysFor('modules'),
  notices: keysFor('notices'),
  // Which phones get notices (GET /push).
  push: keysFor('push'),
  visibility: keysFor('visibility'),
  stars: keysFor('stars'),
  todos: keysFor('todos'),
  // The dock's plus button (GET /plus).
  plus: keysFor('plus'),
  // The platform's lists (GET /lists).
  lists: keysFor('lists'),
  // What a tile can follow (GET /outputs).
  outputs: keysFor('outputs'),
};
