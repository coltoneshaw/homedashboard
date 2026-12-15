import { describe, expect, it } from 'vitest';
import { json, stubApi } from '@/test/renderUi';
import { api, ApiError } from './api';

describe('api', () => {
  it('returns the decoded body', async () => {
    stubApi({ 'GET /api/v1/health': () => json({ status: 'ok' }) });
    await expect(api('GET /health')).resolves.toEqual({ status: 'ok' });
  });

  it("surfaces a validation error's field message", async () => {
    stubApi({
      'POST /api/v1/notices': () =>
        json(
          {
            title: 'Unprocessable Entity',
            detail: 'validation failed',
            errors: [{ location: 'body.body', message: 'expected length >= 1' }],
          },
          422,
        ),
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
      'GET /api/v1/health': () => new Response('nope', { status: 502, statusText: 'Bad Gateway' }),
    });
    await expect(api('GET /health')).rejects.toThrow('502 Bad Gateway');
  });
});

describe('api, for a route with no answer', () => {
  it('resolves on an answer with no body', async () => {
    stubApi({ 'DELETE /api/v1/people/3': () => new Response(null, { status: 204 }) });
    await expect(api('DELETE /people/{id}', { path: { id: 3 } })).resolves.toBeUndefined();
  });

  it("rejects with the server's sentence when refused", async () => {
    stubApi({
      'DELETE /api/v1/people/3': () => json({ title: 'Conflict', detail: 'Still in use' }, 409),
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
    const answer = (_: unknown, url: URL) => {
      asked.push(url.pathname + url.search);
      return json({ date: '2026-12-14', items: [] });
    };
    stubApi({ 'GET /api/v1/todos': answer, 'GET /api/v1/boards/me.3%2Fx': answer });
    await api('GET /todos');
    await api('GET /todos', { query: { personId: 3, date: '2026-12-14' } });
    await api('GET /boards/{key}', { path: { key: 'me.3/x' } });
    expect(asked).toEqual([
      '/api/v1/todos',
      '/api/v1/todos?personId=3&date=2026-12-14',
      '/api/v1/boards/me.3%2Fx',
    ]);
  });
});
