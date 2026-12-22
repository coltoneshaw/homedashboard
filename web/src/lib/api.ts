/**
The one way the app talks to the server. Every call goes through here so
error handling has one shape: a non-2xx answer becomes an ApiError carrying
the status and the server's own explanation.
*/

import { throughLock } from './lock';
import type { Routes } from './routes';

export const API_PREFIX = '/api/v1';

/**
What the server answers a change with on a screen that is locked.
*/
const LOCKED = 423;

const NO_CONTENT = 204;

export class ApiError extends Error {
  readonly status: number;

  /**
  How long the server says to wait, from a Retry-After header, when it sent one.
  */
  readonly retryAfterSeconds?: number;

  constructor(status: number, message: string, retryAfterSeconds?: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    if (retryAfterSeconds !== undefined) this.retryAfterSeconds = retryAfterSeconds;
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

/**
A Retry-After header as whole seconds. Only the seconds form is read.
*/
function secondsToWait(header: string | null): number | undefined {
  return header === null || !/^\d+$/.test(header.trim()) ? undefined : Number(header);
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
    throw new ApiError(
      response.status,
      await problemMessage(response),
      secondsToWait(response.headers.get('Retry-After')),
    );
  }
  return response;
}

/**
A route of the API, as "METHOD /path": the keys of the generated table.
*/
export type Route = keyof Routes;

/**
What a route takes: the parts of its path, its query and its body.
*/
export type RouteInput<R extends Route> = Omit<Routes[R], 'response'>;
type Input<R extends Route> = RouteInput<R>;

/**
True for a route that can be called with nothing: no path part, no body.
*/
export type TakesNothing<R extends Route> = Partial<Input<R>> extends Input<R> ? true : false;

/**
The second argument: needed when the route takes a path part or a body,
and left out when it takes nothing.
*/
type Arguments<R extends Route> =
  Partial<Input<R>> extends Input<R> ? [input?: Input<R>] : [input: Input<R>];

interface Sent {
  path?: Record<string, string | number>;
  query?: Record<string, string | number | boolean | undefined>;
  body?: unknown;
}

function urlOf(template: string, sent: Sent): string {
  const path = template.replaceAll(/\{(\w+)\}/g, (_, name: string) =>
    encodeURIComponent(String(sent.path?.[name])),
  );
  const query = new URLSearchParams();
  const given = Object.entries(sent.query ?? {});
  for (const [name, value] of given) {
    if (value !== undefined) query.set(name, String(value));
  }
  const search = query.toString();
  return search === '' ? path : `${path}?${search}`;
}

/**
Calls the API. The route names the operation, and its types follow from it:

    const family = await api('GET /people');
    await api('PUT /people/{id}', { path: { id }, body: input });

A route that does not exist, a missing path part, a body of the wrong shape
and an answer read as the wrong type are all compile errors, because the
table (`./routes.ts`) is generated from the server. A route with no answer
(204) resolves to nothing.
*/
export function api<R extends Route>(
  route: R,
  ...[input]: Arguments<R>
): Promise<Routes[R]['response']> {
  return call(route, input);
}

/**
`api` for a caller that has already checked what the route takes, and holds
it as one value: `useChange`. Anything else calls `api`.
*/
export async function call<R extends Route>(
  route: R,
  input: RouteInput<R> | undefined,
): Promise<Routes[R]['response']> {
  const [method = 'GET', template = ''] = route.split(' ', 2);
  const sent: Sent = input ?? {};
  const response = await send(method, urlOf(template, sent), sent.body);
  const answer: unknown = response.status === NO_CONTENT ? undefined : await response.json();
  return answer as Routes[R]['response'];
}
