import { describe, expect, it, vi } from 'vitest';
import { refuse, stubApi } from '@/test/renderUi';
import { board, health, session, todoList } from '@/test/wireFixtures';
import { ANSWER_WITHIN, api, apiBlob, ApiError, call } from './api';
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

  it('sends a Blob unchanged with its own content type', async () => {
    const sent = vi.fn<(init: RequestInit | undefined) => void>();
    vi.stubGlobal('fetch', (_url: string, init?: RequestInit) => {
      sent(init);
      return Promise.resolve(Response.json({ heard: '', items: [], unclear: [] }));
    });
    const recording = new Blob(['x'], { type: 'audio/wav' });
    await api('POST /voice/listen', { body: recording });
    const init = sent.mock.calls[0]?.[0];
    expect(init?.body).toBe(recording);
    expect(new Headers(init?.headers).get('Content-Type')).toBe('audio/wav');
    vi.unstubAllGlobals();
  });

  // Only a caller that asks keeps a refusal's body: the health read draws a 503's answer.
  it.each([
    { name: 'keeps it when asked', willKeepBody: true, kept: true },
    { name: 'drops it otherwise', willKeepBody: false, kept: false },
  ])("a refusal's body: $name", async ({ willKeepBody, kept }) => {
    const down = health({ status: 'degraded', database: 'unreachable' });
    stubApi({ 'GET /health': () => Response.json(down, { status: 503 }) });
    let refused: unknown;
    try {
      await call('GET /health', undefined, { willKeepBody });
    } catch (error: unknown) {
      refused = error;
    }
    expect(refused).toBeInstanceOf(ApiError);
    expect(refused instanceof ApiError ? refused.body : 'not thrown').toEqual(
      kept ? down : undefined,
    );
  });

  it('returns the decoded body', async () => {
    stubApi({ 'GET /health': () => health({ status: 'ok' }) });
    await expect(api('GET /health')).resolves.toMatchObject({ status: 'ok' });
  });

  // A validation error names its field and keeps its bare sentence for a form;
  // the line a screen shows (message) is as before.
  it.each([
    {
      name: 'a field message with its location',
      errors: [{ location: 'body.householdName', message: 'expected length >= 1' }],
      message: 'body.householdName: expected length >= 1',
      field: 'body.householdName',
      sentence: 'expected length >= 1',
    },
    {
      name: 'a field message with no location',
      errors: [{ message: 'expected length >= 1' }],
      message: 'expected length >= 1',
      field: undefined,
      sentence: 'expected length >= 1',
    },
    ...[
      { what: 'a number', location: 7 },
      { what: 'an object', location: { at: 'body' } },
      { what: 'null', location: null },
    ].map(({ what, location }) => ({
      name: `a location that is ${what}`,
      errors: [{ location, message: 'expected length >= 1' }],
      message: undefined,
      field: undefined,
      sentence: undefined,
    })),
    {
      name: 'a message that is not words',
      errors: [{ location: 'body.householdName', message: 42 }],
      message: undefined,
      field: undefined,
      sentence: undefined,
    },
    {
      name: 'no field message',
      errors: [],
      message: 'validation failed',
      field: undefined,
      sentence: 'validation failed',
    },
  ])('a refusal with $name', async ({ errors, message, field, sentence }) => {
    stubApi({ 'POST /notices': () => refuse(422, 'validation failed', { errors }) });
    const request = api('POST /notices', {
      body: { type: 'meals.toBuy', kind: 'standing', level: 'attention', title: '' },
    });
    let refused: unknown;
    try {
      await request;
    } catch (error) {
      refused = error;
    }
    expect(refused).toBeInstanceOf(ApiError);
    if (!(refused instanceof ApiError)) return;
    expect(refused.field).toBe(field);
    // A field or sentence that is not words never reaches the error: the
    // sentence is then the line as a screen shows it.
    expect(refused.sentence).toBe(sentence ?? refused.message);
    if (message !== undefined) expect(refused.message).toBe(message);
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

  it.each([
    {
      what: 'a 502 with an HTML body',
      response: () =>
        new Response('<html><body><h1>502 Bad Gateway</h1></body></html>', {
          status: 502,
          statusText: 'Bad Gateway',
          headers: { 'Content-Type': 'text/html' },
        }),
      says: 'The server did not answer.',
    },
    {
      what: 'a 503 with no body',
      response: () => new Response(null, { status: 503, statusText: 'Service Unavailable' }),
      says: 'The server did not answer.',
    },
    {
      what: 'a 502 whose problem has no sentence',
      response: () =>
        new Response('{}', { status: 502, headers: { 'Content-Type': 'application/json' } }),
      says: 'The server did not answer.',
    },
    {
      what: 'a 500 that sent its own sentence',
      response: () =>
        new Response('{"title":"Internal Server Error","detail":"The list could not be read."}', {
          status: 500,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
      says: 'The list could not be read.',
    },
    {
      what: 'a 404 that is not JSON',
      response: () => new Response('nope', { status: 404, statusText: 'Not Found' }),
      says: 'That did not work.',
    },
    {
      what: 'a 413 with an HTML body',
      response: () =>
        new Response('<h1>413 Payload Too Large</h1>', {
          status: 413,
          statusText: 'Payload Too Large',
          headers: { 'Content-Type': 'text/html' },
        }),
      says: 'That did not work.',
    },
  ])('says, for $what: $says', async ({ response, says }) => {
    stubApi({ 'GET /health': response });
    await expect(api('GET /health')).rejects.toThrow(says);
  });

  it('logs method, path and status once when plain words replace a status, and no query', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined);
    stubApi({
      'GET /health': () => new Response('<h1>502</h1>', { status: 502, statusText: 'Bad Gateway' }),
    });
    await expect(api('GET /health', { query: { secret: 'abc' } })).rejects.toThrow(
      'The server did not answer.',
    );
    expect(warn).toHaveBeenCalledTimes(1);
    expect(warn).toHaveBeenCalledWith('GET /health answered 502');
    warn.mockRestore();
  });

  it('logs nothing when the server sent its own sentence', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined);
    stubApi({
      'GET /health': () =>
        new Response('{"detail":"Not today."}', {
          status: 500,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
    });
    await expect(api('GET /health')).rejects.toThrow('Not today.');
    expect(warn).not.toHaveBeenCalled();
    warn.mockRestore();
  });

  it('keeps the status on the error for code, never in the sentence', async () => {
    stubApi({
      'GET /health': () => new Response('nope', { status: 413, statusText: 'Payload Too Large' }),
    });
    await expect(api('GET /health')).rejects.toMatchObject({
      status: 413,
      message: 'That did not work.',
    });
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
        return board({ key: path['key'] ?? '' });
      },
    });
    await api('GET /todos');
    await api('GET /todos', { query: { personId: 3, date: '2026-12-14' } });
    await api('GET /boards/{key}', { path: { key: 'me.3/x' } });
    expect(asked).toEqual(['todos?', 'todos?personId=3&date=2026-12-14', 'board me.3/x']);
  });
});

describe('api, while a sign-out is on its way', () => {
  it('sends GET /session at once', async () => {
    stubApi({ 'GET /session': () => session() });
    setLeaving(true);
    try {
      await expect(api('GET /session')).resolves.toBeDefined();
    } finally {
      setLeaving(false);
    }
  });

  it('holds a read it refuses, pending and never failed, and asks it once the sign-out is over', async () => {
    let asked = 0;
    stubApi({
      'GET /health': () => {
        asked += 1;
        return health();
      },
    });
    setLeaving(true);
    const answer = api('GET /health');
    let isSettled = false;
    void answer
      .then(() => {
        isSettled = true;
      })
      .catch(() => {
        isSettled = true;
      });
    await Promise.resolve();
    await Promise.resolve();
    expect(isSettled).toBe(false);
    expect(asked).toBe(0);
    setLeaving(false);
    await expect(answer).resolves.toBeDefined();
    expect(asked).toBe(1);
  });

  it('refuses a write at once', async () => {
    stubApi({});
    setLeaving(true);
    try {
      await expect(api('DELETE /boards/{key}', { path: { key: 'today' } })).rejects.toThrow(
        ApiError,
      );
    } finally {
      setLeaving(false);
    }
  });
});

const picture = (type: string) => () =>
  new Response(new Uint8Array([1, 2, 3]), { headers: { 'Content-Type': type } });
const ask = () => apiBlob('GET /house/cameras/{id}/snapshot', { path: { id: 'camera.driveway' } });

describe('apiBlob', () => {
  it.each(['image/jpeg', 'image/png', 'image/jpeg; charset=binary'])(
    'returns the bytes of a %s answer',
    async (type) => {
      stubApi({ 'GET /house/cameras/{id}/snapshot': picture(type) });
      const blob = await ask();
      expect(blob).toBeInstanceOf(Blob);
      expect(blob.size).toBe(3);
    },
  );

  it.each([
    { name: 'a service token', status: 403, sentence: 'This is not for a token.' },
    { name: 'a camera that is not there', status: 404, sentence: 'No such thing.' },
    {
      name: 'a house that did not answer',
      status: 409,
      sentence: 'Home Assistant did not answer.',
    },
    { name: 'a locked screen nobody opens', status: 423, sentence: 'This screen is locked.' },
  ])('carries the server sentence for $name', async ({ status, sentence }) => {
    stubApi({ 'GET /house/cameras/{id}/snapshot': () => refuse(status, sentence) });
    await expect(ask()).rejects.toMatchObject({ status, message: sentence });
  });

  it.each([
    'text/html',
    'application/json',
    'image/svg+xml',
    'image/gif',
    'text/xml',
    'application/octet-stream',
    '',
  ])('never turns a %s answer into a picture', async (type) => {
    stubApi({
      'GET /house/cameras/{id}/snapshot': () =>
        new Response('<html>', { headers: type ? { 'Content-Type': type } : {} }),
    });
    await expect(ask()).rejects.toMatchObject({
      message: 'The server did not send a picture.',
    });
  });

  it('asks for an image, not JSON', async () => {
    let accept: string | null = null;
    stubApi({
      'GET /house/cameras/{id}/snapshot': ({ headers }) => {
        accept = headers.get('Accept');
        return picture('image/jpeg')();
      },
    });
    await ask();
    expect(accept).toBe('image/*');
  });
});

describe('apiBlob, for a route that answers a sound', () => {
  it('sends the body as JSON, asks for audio/wav and returns the bytes', async () => {
    let seen: { body: unknown; accept: string | null } | undefined;
    stubApi({
      'POST /speech/say': ({ body, headers }) => {
        seen = { body, accept: headers.get('Accept') };
        return new Response(new Uint8Array([82, 73, 70, 70]), {
          headers: { 'Content-Type': 'audio/wav' },
        });
      },
    });
    const sound = await apiBlob('POST /speech/say', { body: { text: 'Hello.' } });
    expect(sound.size).toBe(4);
    expect(seen).toEqual({ body: { text: 'Hello.' }, accept: 'audio/wav' });
  });

  it.each([
    { what: 'a page of HTML', type: 'text/html' },
    { what: 'a picture', type: 'image/png' },
  ])('refuses $what in place of a sound', async ({ type }) => {
    stubApi({
      'POST /speech/say': () => new Response('x', { headers: { 'Content-Type': type } }),
    });
    await expect(apiBlob('POST /speech/say', { body: { text: 'Hello.' } })).rejects.toThrow(
      'The server did not send a sound.',
    );
  });
});

function fetchHanging(init?: RequestInit): Promise<Response> {
  return new Promise((_resolve, reject) => {
    init?.signal?.addEventListener('abort', () => {
      reject(new DOMException('aborted', 'AbortError'));
    });
  });
}

describe('api, on a link that never answers', () => {
  it('gives up on a read with no answer and says the server cannot be reached', async () => {
    vi.useFakeTimers();
    vi.stubGlobal('fetch', (_url: string, init?: RequestInit) => fetchHanging(init));
    const gaveUp = expect(api('GET /health')).rejects.toMatchObject({
      status: 0,
      message: 'The server cannot be reached.',
    });
    await vi.advanceTimersByTimeAsync(ANSWER_WITHIN);
    await gaveUp;
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it('never cuts off a read that has started answering', async () => {
    vi.useFakeTimers();
    const bytes = new TextEncoder().encode(JSON.stringify(health()));
    vi.stubGlobal('fetch', () => {
      const body = new ReadableStream<Uint8Array>({
        start(controller) {
          setTimeout(() => {
            controller.enqueue(bytes);
            controller.close();
          }, ANSWER_WITHIN * 2);
        },
      });
      return Promise.resolve(
        new Response(body, { headers: { 'Content-Type': 'application/json' } }),
      );
    });
    const asked = api('GET /health');
    await vi.advanceTimersByTimeAsync(ANSWER_WITHIN * 2);
    await expect(asked).resolves.toMatchObject({ status: health().status });
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });
});
