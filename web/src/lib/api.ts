/**
The one way the app talks to the server. Every call goes through here so
error handling has one shape: a non-2xx answer becomes an ApiError carrying
the status and the server's own explanation.
*/

import { throughLock } from './lock';

export const API_PREFIX = '/api/v1';

/**
What the server answers a change with on a screen that is locked.
*/
const LOCKED = 423;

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

async function send(method: string, path: string, body?: unknown): Promise<Response> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  const init: RequestInit = { method, headers };
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(body);
  }
  const attempt = () => fetch(`${API_PREFIX}${path}`, init);
  let response = await attempt();
  if (response.status === LOCKED) {
    // Kid lock: ask for a parent's PIN and make the change again with it.
    const again = await throughLock(attempt);
    if (again.isOpen) response = again.value;
  }
  if (!response.ok) {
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
