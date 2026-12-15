import { describe, expect, it } from 'vitest';
import { json, stubApi } from '@/test/renderUi';
import { ApiError, apiJson, apiVoid } from './api';

describe('apiJson', () => {
  it('returns the decoded body', async () => {
    stubApi({ 'GET /api/v1/thing': () => json({ ok: true }) });
    await expect(apiJson<{ ok: boolean }>('GET', '/thing')).resolves.toEqual({ ok: true });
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
