import { describe, expect, it } from 'vitest';
import { refuse, stubApi } from '@/test/renderUi';
import { health, session, todoList } from '@/test/wireFixtures';
import { api, ApiError } from './api';
import { setLeaving } from './leaving';

describe('api', () => {
  it.each([
    {
      name: 'names the problem type the server sent',
      more: { type: 'recipe_changed' },
      type: 'recipe_changed',
    },
    { name: 'has no type when the server named none', more: {}, type: undefined },
  ])('a refusal $name', async ({ more, type }) => {
    stubApi({ 'POST /notices': () => refuse(409, 'This recipe changed.', more) });
    const request = api('POST /notices', {
      body: { type: 'meals.toBuy', kind: 'standing', level: 'attention', title: 'x' },
    });
    await expect(request).rejects.toMatchObject({
      status: 409,
      message: 'This recipe changed.',
      problemType: type,
    });
  });

  it('returns the decoded body', async () => {
    stubApi({ 'GET /health': () => health({ status: 'ok' }) });
    await expect(api('GET /health')).resolves.toMatchObject({ status: 'ok' });
  });

  it("surfaces a validation error's field message", async () => {
    stubApi({
      'POST /notices': () =>
        refuse(422, 'validation failed', {
          errors: [{ location: 'body.body', message: 'expected length >= 1' }],
        }),
    });
    const request = api('POST /notices', {
      body: { type: 'meals.toBuy', kind: 'standing', level: 'attention', title: '' },
    });
    await expect(request).rejects.toBeInstanceOf(ApiError);
    await expect(request).rejects.toMatchObject({
      status: 422,
      message: 'body.body: expected length >= 1',
    });
  });

  it('falls back to the status line when the body is not JSON', async () => {
    stubApi({
      'GET /health': () => new Response('nope', { status: 502, statusText: 'Bad Gateway' }),
    });
    await expect(api('GET /health')).rejects.toThrow('502 Bad Gateway');
  });
});

describe('api, for a route with no answer', () => {
  it('resolves on an answer with no body', async () => {
    stubApi({ 'DELETE /people/{id}': () => new Response(null, { status: 204 }) });
    await expect(api('DELETE /people/{id}', { path: { id: 3 } })).resolves.toBeUndefined();
  });

  it("rejects with the server's sentence when refused", async () => {
    stubApi({
      'DELETE /people/{id}': () => refuse(409, 'Still in use'),
    });
    await expect(api('DELETE /people/{id}', { path: { id: 3 } })).rejects.toMatchObject({
      status: 409,
      message: 'Still in use',
    });
  });
});

describe('api, building the address', () => {
  it('fills the path, escaped, and leaves out a query nobody gave', async () => {
    const asked: string[] = [];
    stubApi({
      'GET /todos': ({ query }) => {
        asked.push(`todos?${query.toString()}`);
        return todoList();
      },
      'GET /boards/{key}': ({ path }) => {
        asked.push(`board ${path['key'] ?? ''}`);
        return {
          key: path['key'] ?? '',
          isArranged: false,
          items: [],
          canArrange: false,
          isLocked: false,
        };
      },
    });
    await api('GET /todos');
    await api('GET /todos', { query: { personId: 3, date: '2026-12-14' } });
    await api('GET /boards/{key}', { path: { key: 'me.3/x' } });
    expect(asked).toEqual(['todos?', 'todos?personId=3&date=2026-12-14', 'board me.3/x']);
  });
});

describe('api, while a sign-out is on its way', () => {
  it.each([
    { route: 'GET /health' as const, sent: false },
    { route: 'GET /session' as const, sent: true },
  ])('$route is sent: $sent', async ({ route, sent }) => {
    let asked = 0;
    stubApi({
      'GET /health': () => {
        asked += 1;
        return health();
      },
      'GET /session': () => {
        asked += 1;
        return session();
      },
    });
    setLeaving(true);
    try {
      const answer = api(route);
      await (sent
        ? expect(answer).resolves.toBeDefined()
        : expect(answer).rejects.toThrow(ApiError));
      expect(asked).toBe(sent ? 1 : 0);
    } finally {
      setLeaving(false);
    }
  });
});
