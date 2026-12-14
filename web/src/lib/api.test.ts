import { fireEvent } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { json, stubApi } from '@/test/renderUi';
import { ApiError, apiJson, apiVoid, onUnauthorized, withQuery } from './api';

/**
Stubs one endpoint and records the X-HD-Active header of each request to it.
*/
function recordActiveHeader(): (string | null)[] {
  const seen: (string | null)[] = [];
  stubApi({
    'GET /api/v1/thing': ({ headers }) => {
      seen.push(headers.get('X-HD-Active'));
      return json({});
    },
  });
  return seen;
}

describe('apiJson', () => {
  it('returns the decoded body', async () => {
    stubApi({ 'GET /api/v1/thing': () => json({ ok: true }) });
    await expect(apiJson<{ ok: boolean }>('GET', '/thing')).resolves.toEqual({ ok: true });
  });

  it('sends the body as JSON', async () => {
    const bodies: unknown[] = [];
    stubApi({
      'POST /api/v1/thing': ({ body, headers }) => {
        bodies.push(body, headers.get('Content-Type'));
        return json({ ok: true });
      },
    });
    await apiJson('POST', '/thing', { name: 'Pillow fort' });
    expect(bodies).toEqual([{ name: 'Pillow fort' }, 'application/json']);
  });

  it("surfaces a validation error's field message", async () => {
    stubApi({
      'POST /api/v1/thing': () =>
        json(
          {
            title: 'Unprocessable Entity',
            detail: 'validation failed',
            errors: [{ location: 'body.body', message: 'expected length >= 1' }],
          },
          422,
        ),
    });
    const request = apiJson('POST', '/thing', {});
    await expect(request).rejects.toBeInstanceOf(ApiError);
    await expect(request).rejects.toMatchObject({
      status: 422,
      message: 'body.body: expected length >= 1',
    });
  });

  it('falls back to the status line when the body is not JSON', async () => {
    stubApi({
      'GET /api/v1/thing': () => new Response('nope', { status: 502, statusText: 'Bad Gateway' }),
    });
    await expect(apiJson('GET', '/thing')).rejects.toThrow('502 Bad Gateway');
  });
});

describe('apiVoid', () => {
  it('resolves on an answer with no body', async () => {
    stubApi({ 'DELETE /api/v1/thing/3': () => new Response(null, { status: 204 }) });
    await expect(apiVoid('DELETE', '/thing/3')).resolves.toBeUndefined();
  });

  it("rejects with the server's sentence when refused", async () => {
    stubApi({
      'DELETE /api/v1/thing/3': () => json({ title: 'Conflict', detail: 'Still in use' }, 409),
    });
    await expect(apiVoid('DELETE', '/thing/3')).rejects.toMatchObject({
      status: 409,
      message: 'Still in use',
    });
  });
});

describe('X-HD-Active', () => {
  it('is not sent by a poll when nobody has touched the screen', async () => {
    const seen = recordActiveHeader();
    await apiJson('GET', '/thing');
    await apiJson('GET', '/thing');
    expect(seen).toEqual([null, null]);
  });

  it('is sent once on the first request after input, and not on the next', async () => {
    const seen = recordActiveHeader();
    fireEvent.pointerDown(document.body);
    fireEvent.keyDown(document.body, { key: 'a' });
    await apiJson('GET', '/thing');
    await apiJson('GET', '/thing');
    expect(seen).toEqual(['1', null]);
  });

  it('is sent again after more input', async () => {
    const seen = recordActiveHeader();
    fireEvent.keyDown(document.body, { key: 'a' });
    await apiJson('GET', '/thing');
    fireEvent.pointerDown(document.body);
    await apiJson('GET', '/thing');
    expect(seen).toEqual(['1', '1']);
  });
});

describe('onUnauthorized', () => {
  it('tells its listeners about a 401, and stops when asked to', async () => {
    stubApi({ 'GET /api/v1/todos': () => json({ title: 'Unauthorized' }, 401) });
    const listener = vi.fn();
    const stop = onUnauthorized(listener);

    await expect(apiJson('GET', '/todos')).rejects.toMatchObject({ status: 401 });
    expect(listener).toHaveBeenCalledTimes(1);

    stop();
    await expect(apiJson('GET', '/todos')).rejects.toMatchObject({ status: 401 });
    expect(listener).toHaveBeenCalledTimes(1);
  });

  it('tells them about a 403 too: a PIN session that ended leaves the device, which is refused', async () => {
    stubApi({ 'GET /api/v1/people/details': () => json({ title: 'Forbidden' }, 403) });
    const listener = vi.fn();
    const stop = onUnauthorized(listener);

    await expect(apiJson('GET', '/people/details')).rejects.toMatchObject({ status: 403 });
    expect(listener).toHaveBeenCalledTimes(1);
    stop();
  });

  it('stays quiet for other refusals and for the session request itself', async () => {
    stubApi({
      'GET /api/v1/todos': () => json({ title: 'Conflict' }, 409),
      'GET /api/v1/session': () => json({ title: 'Unauthorized' }, 401),
    });
    const listener = vi.fn();
    const stop = onUnauthorized(listener);

    await expect(apiJson('GET', '/todos')).rejects.toMatchObject({ status: 409 });
    await expect(apiJson('GET', '/session')).rejects.toMatchObject({ status: 401 });
    expect(listener).not.toHaveBeenCalled();
    stop();
  });
});

describe('withQuery', () => {
  it('adds the parameters as a query string', () => {
    expect(withQuery('/todos', { date: '2026-12-14', personId: 3 })).toBe(
      '/todos?date=2026-12-14&personId=3',
    );
  });

  it('leaves out anything undefined or empty', () => {
    expect(withQuery('/todos', { date: undefined, source: '', personId: 3 })).toBe(
      '/todos?personId=3',
    );
  });

  it('returns the path alone when nothing is left', () => {
    expect(withQuery('/todos', { date: undefined })).toBe('/todos');
  });

  it('escapes what needs escaping', () => {
    expect(withQuery('/recipes', { q: 'mac & cheese' })).toBe('/recipes?q=mac+%26+cheese');
  });
});
