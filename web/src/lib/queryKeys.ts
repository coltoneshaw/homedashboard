/**
Every query key in one place, so "what does this mutation invalidate" is
answered by reading one file rather than by grepping string literals.

One root per area. The root string is also the live-update topic: a mutation
invalidates `qk.<root>.all()` for the roots its endpoint lists, and the event
stream does the same on every other screen.

This file is complete. Features use the roots here; nobody appends.
*/
function keys<R extends string>(root: R) {
  return {
    all: () => [root] as const,
    list: (parameters: Record<string, string | number> = {}) => [root, 'list', parameters] as const,
    detail: (id: number | string) => [root, 'detail', id] as const,
    sub: (name: string, parameters: Record<string, string | number> = {}) =>
      [root, name, parameters] as const,
  };
}

export const qk = {
  health: keys('health'),
  session: keys('session'),
  settings: keys('settings'),
  people: keys('people'),
  pillars: keys('pillars'),
  devices: keys('devices'),
  tokens: keys('tokens'),
  integrations: keys('integrations'),
  todos: keys('todos'),
  stars: keys('stars'),
  chores: keys('chores'),
  tasks: keys('tasks'),
  rewards: keys('rewards'),
  themes: keys('themes'),
  calendar: keys('calendar'),
  weather: keys('weather'),
  webhooks: keys('webhooks'),
  meals: keys('meals'),
  goals: keys('goals'),
  year: keys('year'),
  reset: keys('reset'),
  today: keys('today'),
  dashboard: keys('dashboard'),
  modules: keys('modules'),
  notices: keys('notices'),
};
