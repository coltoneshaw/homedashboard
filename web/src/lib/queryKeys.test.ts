import { describe, expect, it } from 'vitest';
import { qk } from './queryKeys';

describe('qk', () => {
  it('starts every key with its root, so invalidating the root reaches all of them', () => {
    for (const [root, key] of Object.entries(qk)) {
      expect(key.all()).toEqual([root]);
      expect(key.list()[0]).toBe(root);
      expect(key.detail(7)[0]).toBe(root);
      expect(key.sub('week')[0]).toBe(root);
    }
  });

  it('keeps list, detail and sub keys apart', () => {
    expect(qk.todos.list({ date: '2026-12-14', personId: 3 })).toEqual([
      'todos',
      'list',
      { date: '2026-12-14', personId: 3 },
    ]);
    expect(qk.goals.detail(12)).toEqual(['goals', 'detail', 12]);
    expect(qk.meals.sub('week', { start: '2026-12-14' })).toEqual([
      'meals',
      'week',
      { start: '2026-12-14' },
    ]);
    expect(qk.chores.list()).toEqual(['chores', 'list', {}]);
  });

  it('has a root for every live-update topic', () => {
    expect(Object.keys(qk)).toEqual([
      'health',
      'session',
      'settings',
      'people',
      'pillars',
      'devices',
      'tokens',
      'integrations',
      'todos',
      'stars',
      'chores',
      'tasks',
      'rewards',
      'themes',
      'calendar',
      'weather',
      'webhooks',
      'meals',
      'goals',
      'year',
      'reset',
      'today',
      'dashboard',
      'modules',
      'notices',
    ]);
  });
});
