/**
The one way the app talks to the server. Every call goes through here so
error handling has one shape: a non-2xx answer becomes an ApiError carrying
the status and the server's own explanation.
*/
import { hasUnreportedActivity, markActivityReported } from './activity';

const API_PREFIX = '/api/v1';

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

/**
The RFC 9457 problem document huma answers errors with.
*/
interface Problem {
  title?: string;
  detail?: string;
  errors?: { message?: string; location?: string }[];
}

function isProblem(value: unknown): value is Problem {
  return typeof value === 'object' && value !== null;
}

/**
The most specific human sentence the error carries: a validation error's
field message, then the detail, then the title, then the status line.
*/
async function problemMessage(response: Response): Promise<string> {
  const fallback = `${String(response.status)} ${response.statusText}`.trim();
  try {
    const body: unknown = await response.json();
    if (!isProblem(body)) return fallback;
    const field = body.errors?.[0];
    if (field?.message !== undefined) {
      return field.location === undefined ? field.message : `${field.location}: ${field.message}`;
    }
    return body.detail ?? body.title ?? fallback;
  } catch {
    return fallback;
  }
}

const unauthorizedListeners = new Set<() => void>();

/**
Calls the listener whenever the server answers 401 or 403: the device token
is gone, or the PIN session behind this page is (the device under it still
answers, so that one is a 403). The session provider listens and asks for the
session again, so the screen falls back to what it may still show. A 403 that
is a plain "not yours to change" costs one extra session request and changes
nothing. Returns the function that stops listening.
*/
export function onUnauthorized(listener: () => void): () => void {
  unauthorizedListeners.add(listener);
  return () => {
    unauthorizedListeners.delete(listener);
  };
}

/**
Adds a query string to a path, leaving out anything undefined or empty, so a
hook can pass its optional filters straight through.
*/
export function withQuery(
  path: string,
  parameters: Record<string, string | number | boolean | undefined>,
): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(parameters)) {
    if (value !== undefined && value !== '') search.set(key, String(value));
  }
  const query = search.toString();
  return query === '' ? path : `${path}?${query}`;
}

async function send(method: string, path: string, body?: unknown): Promise<Response> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  const init: RequestInit = { method, headers };
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(body);
  }
  // The first request after someone touched the screen says so. The server
  // keeps a PIN session alive on these and on writes, never on polling.
  if (hasUnreportedActivity()) {
    headers['X-HD-Active'] = '1';
    markActivityReported();
  }

  const response = await fetch(`${API_PREFIX}${path}`, init);
  if (!response.ok) {
    // Not for the session request itself: its listener asks for the session
    // again, and a server that answered that with a 401 would be asked forever.
    if (path !== '/session' && (response.status === 401 || response.status === 403)) {
      for (const listener of unauthorizedListeners) listener();
    }
    throw new ApiError(response.status, await problemMessage(response));
  }
  return response;
}

/**
A request whose answer is a JSON body of type T.
*/
export async function apiJson<T>(method: string, path: string, body?: unknown): Promise<T> {
  const response = await send(method, path, body);
  return (await response.json()) as T;
}

/**
A request whose answer has no body (204).
*/
export async function apiVoid(method: string, path: string, body?: unknown): Promise<void> {
  await send(method, path, body);
}
