import { describe, expect, it } from 'vitest';
import { keysFor, qk } from './queryKeys';
import { routeTopics } from './routes';

describe('query keys', () => {
  it('starts every key with its root, so invalidating the root reaches all of them', () => {
    for (const [root, key] of Object.entries(qk)) {
      expect(key.all()).toEqual([root]);
      expect(key.list()[0]).toBe(root);
      expect(key.detail(7)[0]).toBe(root);
      expect(key.sub('week')[0]).toBe(root);
    }
  });

  it('gives a module keys of its own under its id', () => {
    const keys = keysFor('plants');
    expect(keys.all()).toEqual(['plants']);
    expect(keys.list({ date: '2026-12-14', personId: 3 })).toEqual([
      'plants',
      'list',
      { date: '2026-12-14', personId: 3 },
    ]);
    expect(keys.detail(12)).toEqual(['plants', 'detail', 12]);
    expect(keys.sub('week', { start: '2026-12-14' })).toEqual([
      'plants',
      'week',
      { start: '2026-12-14' },
    ]);
  });

  it('has a root for every topic a platform write names', () => {
    // A module's topics are its own id, and its keys its own (keysFor): these
    // are the ones shared screens hold, and the modules a platform write tells.
    const shared = new Set([
      'todos',
      'contacts',
      'stars',
      'goals',
      'calendar',
      'money',
      'chores',
      'rewards',
      'meals',
      'movies',
      'house',
      'projects',
      'fitness',
      'themes',
      'today',
      'basics',
      'me',
    ]);
    const named = new Set(Object.values(routeTopics).flat());
    for (const topic of named) {
      if (shared.has(topic)) continue;
      expect(Object.keys(qk)).toContain(topic);
    }
  });
});
