/**
The one way the app talks to the server. Every call goes through here so
error handling has one shape: a non-2xx answer becomes an ApiError carrying
the status and the server's own explanation.
*/

import { isActive } from './activity';
import { isOpenWhileLeaving, whenNotLeaving } from './leaving';
import { hasLockPad, throughLock } from './lock';
import { throughParent } from './parentPin';
import type { BytesRoute, JsonRoute, Routes } from './routes';
import { noteAnswer } from './sameAnswer';

export const API_PREFIX = '/api/v1';

/**
What the server answers a change with on a screen that is locked.
*/
const LOCKED = 423;

const NO_CONTENT = 204;

const UNAUTHORIZED = 401;
const FORBIDDEN = 403;
const TOO_MANY = 429;

/**
The header a parent's PIN rides in, on one write only (docs/api.md, "A
parent's PIN on the pad").
*/
const PARENT_PIN = 'X-Parent-Pin';

/**
Says a request is the person at the screen using it (`./activity`): the
server counts it toward a PIN session's idle time.
*/
const ACTIVE = 'X-HD-Active';

/**
The problem type of a 403 that a parent's PIN would undo.
*/
const PARENT_NEEDED = 'parent_needed';

const READS = new Set(['GET', 'HEAD', 'OPTIONS']);

/**
Signing in and out, setup, enrolling and claiming a screen count their own
credentials, so a parent's PIN never goes with them.
*/
const OWN_CREDENTIALS = /^\/(?:session|devices\/claims)(?:[/?]|$)/;

const SCREEN_LOCK = /^\/session\/lock(?:\?|$)/;

export class ApiError extends Error {
  readonly status: number;

  /**
  How long the server says to wait, from a Retry-After header, when it sent one.
  */
  readonly retryAfterSeconds?: number;

  /**
  The problem type the server named, when it named one: `recipe_changed`, `parent_needed`.
  A screen that acts on a kind of refusal reads this, never the sentence.
  */
  readonly problemType?: string;

  /**
  The field a validation error is about, as the server located it:
  `body.householdName`. A form puts `sentence` under that field.
  */
  readonly field?: string;

  /**
  The sentence alone, without the field it is about: what a form shows under
  the field. `message` keeps the field in front for a screen that shows one line.
  */
  readonly sentence: string;

  /**
  The body of the refusal as JSON, only when the caller asked for it with
  `willKeepBody` and it had one. A route whose failure still says something, such
  as `GET /health` answering 503 with what is down, reads it.
  */
  readonly body?: unknown;

  constructor(
    status: number,
    message: string,
    {
      retryAfterSeconds,
      problemType,
      field,
      sentence = message,
      body,
    }: {
      retryAfterSeconds?: number;
      problemType?: string;
      field?: string;
      sentence?: string;
      body?: unknown;
    } = {},
  ) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.sentence = sentence;
    if (retryAfterSeconds !== undefined) this.retryAfterSeconds = retryAfterSeconds;
    if (problemType !== undefined) this.problemType = problemType;
    if (field !== undefined) this.field = field;
    if (body !== undefined) this.body = body;
  }
}

/**
The RFC 9457 problem document huma answers errors with.
*/
interface Problem {
  type?: string;
  title?: string;
  detail?: string;
  errors?: { message?: string; location?: string }[];
}

function isProblem(value: unknown): value is Problem {
  return typeof value === 'object' && value !== null;
}

/**
A PIN pad was put up for a change and closed without a PIN. That is the person's own choice, not a
failure: nothing is said about it. It is still thrown, so the change is known not to have been made
(a dialog stays open with what was typed), and `useChange` keeps it out of `error` and the
callbacks. Its message is empty and its status is the refusal that asked for the pad.
*/
export class PadClosed extends ApiError {
  constructor(status: number) {
    super(status, '');
    this.name = 'PadClosed';
  }
}

/**
What a failed tile says when the server sent no sentence of its own.
*/
const SERVER_SILENT = 'The server did not answer.';

/**
What a refused request says when the server sent no sentence ("404 Not Found" is not for the
family). The status stays on the ApiError, for code.
*/
const REFUSED_SILENT = 'That did not work.';

function isServerFault(status: number): boolean {
  return status >= 500;
}

/**
The most specific human sentence the error carries: a validation error's
field message, then the detail, then the title, then the status line.
*/
async function problemMessage(response: Response): Promise<string> {
  // A gateway or a crashed server answers in its own words ("502 Bad Gateway", an HTML page):
  // the family reads one plain sentence, never the status line.
  const fallback = isServerFault(response.status) ? SERVER_SILENT : REFUSED_SILENT;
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
The problem type a refusal names, if it names one.
*/
async function problemTypeOf(response: Response): Promise<string | undefined> {
  try {
    const body: unknown = await response.json();
    return isProblem(body) ? body.type : undefined;
  } catch {
    return undefined;
  }
}

/**
The body of a refusal as JSON, or nothing when it is not JSON.
*/
async function bodyOf(response: Response): Promise<unknown> {
  try {
    const body: unknown = await response.json();
    return body;
  } catch {
    return undefined;
  }
}

/**
The field a validation error is about and its bare sentence, when the
server located the first one.
*/
async function fieldOf(response: Response): Promise<{ field?: string; sentence?: string }> {
  try {
    const body: unknown = await response.json();
    const errors: unknown = isProblem(body) ? body.errors : undefined;
    const first: unknown = Array.isArray(errors) ? errors[0] : undefined;
    // Only words reach a field or a sentence: a number, an object or null from
    // the body is no location and no message.
    if (typeof first !== 'object' || first === null) return {};
    const { location, message } = first as Record<string, unknown>;
    return typeof location === 'string' && typeof message === 'string'
      ? { field: location, sentence: message }
      : {};
  } catch {
    return {};
  }
}

/**
A Retry-After header as whole seconds. Only the seconds form is read.
*/
function secondsToWait(header: string | null): number | undefined {
  return header === null || !/^\d+$/.test(header.trim()) ? undefined : Number(header);
}

/**
True for a write a parent's PIN may go with: never a read, and never a
request that carries credentials of its own. `/session/lock` is a parent's
write like any other.
*/
function canCarryParentPin(method: string, path: string): boolean {
  return !READS.has(method) && (SCREEN_LOCK.test(path) || !OWN_CREDENTIALS.test(path));
}

/**
True for a 403 whose problem type says a parent would be let through.
*/
async function isParentNeeded(response: Response): Promise<boolean> {
  if (response.status !== FORBIDDEN) return false;
  try {
    const body: unknown = await response.clone().json();
    return isProblem(body) && body.type === PARENT_NEEDED;
  } catch {
    return false;
  }
}

/**
Asks for a parent's PIN and sends the write again with it, once per PIN
typed. A wrong PIN, or one that is not a parent's, shows the server's
sentence on the pad for another try; a screen that takes no PIN for a while
shows its sentence and takes no more. The answer is the write's own once a
PIN let it through. A pad closed without one is `PadClosed`; with no pad to
put up, it is the first refusal, unchanged.
*/
async function asParent(
  write: (pin: string) => Promise<Response>,
  refused: Response,
): Promise<Response> {
  let answer: Response | undefined;
  let failure: { error: unknown } | undefined;
  const { isAsked } = await throughParent(async (pin) => {
    let response: Response;
    try {
      response = await write(pin);
    } catch (error: unknown) {
      failure = { error };
      return { outcome: 'done' };
    }
    if (response.status === UNAUTHORIZED || response.status === FORBIDDEN) {
      return { outcome: 'again', sentence: await problemMessage(response) };
    }
    if (response.status === TOO_MANY) {
      return { outcome: 'stop', sentence: await problemMessage(response) };
    }
    answer = response;
    return { outcome: 'done' };
  });
  if (failure) throw failure.error;
  if (answer) return answer;
  // Nobody got through: a pad that was put up and closed says nothing; no pad is the refusal.
  if (isAsked) throw new PadClosed(refused.status);
  return refused;
}

async function send(
  method: string,
  path: string,
  body: unknown,
  isPersons: boolean,
  willAsk: boolean,
  signal?: AbortSignal,
  accept = 'application/json',
  willKeepBody = false,
): Promise<Response> {
  // Each request gets headers of its own, so a PIN goes with one request only.
  const request = (pin?: string) => {
    const headers: Record<string, string> = { Accept: accept };
    const init: RequestInit = { method, headers, ...(signal && { signal }) };
    if (body !== undefined) {
      // A recording goes as the bytes it is, with its own type; anything else is JSON.
      if (body instanceof Blob) {
        headers['Content-Type'] = body.type;
        init.body = body;
      } else {
        headers['Content-Type'] = 'application/json';
        init.body = JSON.stringify(body);
      }
    }
    if (pin !== undefined) headers[PARENT_PIN] = pin;
    // Sent just after a tap or key: the person is using the screen.
    if (isPersons) headers[ACTIVE] = '1';
    return fetch(`${API_PREFIX}${path}`, init);
  };
  const attempt = () => request();
  let response = await attempt();
  if (willAsk && response.status === LOCKED && !hasLockPad() && canCarryParentPin(method, path)) {
    // A locked away wall has no lock pad: the parent's pad sends the PIN with this one write.
    response = await asParent(request, response);
  } else if (willAsk && response.status === LOCKED) {
    // Kid lock: ask for a parent's PIN and make the change again with it.
    const again = await throughLock(attempt);
    if (again.isOpen) response = again.value;
    else if (again.isAsked) throw new PadClosed(response.status);
  }
  if (willAsk && canCarryParentPin(method, path) && (await isParentNeeded(response))) {
    // Only a parent may: ask for a parent's PIN and send this one write with it.
    response = await asParent(request, response);
  }
  if (!response.ok) {
    const problemType = await problemTypeOf(response.clone());
    const about = await fieldOf(response.clone());
    const body = willKeepBody ? await bodyOf(response.clone()) : undefined;
    const sentence = await problemMessage(response);
    if (sentence === SERVER_SILENT || sentence === REFUSED_SILENT) {
      // The wall's console is read when something goes wrong: the family read the plain
      // words, this keeps what happened. Method, path and status only, never a query or a body.
      console.warn(
        `${method} ${path.split('?', 1)[0] ?? path} answered ${String(response.status)}`,
      );
    }
    const retryAfterSeconds = secondsToWait(response.headers.get('Retry-After'));
    throw new ApiError(response.status, sentence, {
      ...(retryAfterSeconds !== undefined && { retryAfterSeconds }),
      ...(problemType !== undefined && { problemType }),
      ...about,
      ...(body !== undefined && { body }),
    });
  }
  return response;
}

/**
A route of the API, as "METHOD /path": the keys of the generated table.
*/
export type Route = JsonRoute;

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
How long a read waits for the server to start answering. On weak Wi-Fi a
request can hang and never end, and a query waiting on it is never asked
again; one that runs out fails as unreachable, and the page asks again.
Only the start: an answer still arriving is never cut off.
*/
export const ANSWER_WITHIN = 30_000;

/**
A signal that aborts when `ANSWER_WITHIN` runs out before `stop`, or when the caller's own does.
*/
function answeredWithin(callers?: AbortSignal) {
  const controller = new AbortController();
  let hasRunOut = false;
  const timer = setTimeout(() => {
    hasRunOut = true;
    controller.abort();
  }, ANSWER_WITHIN);
  const callerAborted = () => {
    controller.abort();
  };
  if (callers?.aborted === true) controller.abort();
  callers?.addEventListener('abort', callerAborted, { once: true });
  return {
    signal: controller.signal,
    hasRunOut: () => hasRunOut,
    stop: () => {
      clearTimeout(timer);
    },
  };
}

/**
`api` for a caller that has already checked what the route takes, and holds
it as one value (`useChange`), or that needs `options` (the session read,
with a `signal`). Anything else calls `api`.

`willAsk: false` is for a write nobody asked for, such as marking a log seen:
a 423 or a `parent_needed` 403 is thrown as it is and never brings up a PIN pad.
`signal` calls the request off (a read that has waited too long).
`willKeepBody` keeps a refusal's body on the `ApiError`, for the one read whose
failure still says something (`GET /health` answering 503).
*/
export async function call<R extends Route>(
  route: R,
  input: RouteInput<R> | undefined,
  options: { willAsk?: boolean; signal?: AbortSignal; willKeepBody?: boolean } = {},
): Promise<Routes[R]['response']> {
  // A sign-out on its way: the screen is a bare wall and asks nothing else. A
  // screen sees this only after a touch found the server away (photos cover
  // it otherwise), so it says what it says then.
  const [method = 'GET', template = ''] = route.split(' ', 2);
  // A read the sign-out refuses waits for it to end and is then asked as whoever the screen is by
  // then: it is pending, never failed, so no shell says a screen could not load. A write is refused.
  if (!isOpenWhileLeaving(route)) {
    if (method !== 'GET') throw new ApiError(0, 'The server cannot be reached.');
    await whenNotLeaving(options.signal);
    if (options.signal?.aborted === true) throw new ApiError(0, 'The server cannot be reached.');
  }
  const sent: Sent = input ?? {};
  const limit = method === 'GET' ? answeredWithin(options.signal) : undefined;
  let response: Response;
  try {
    response = await send(
      method,
      urlOf(template, sent),
      sent.body,
      isActive(route),
      options.willAsk ?? true,
      limit?.signal ?? options.signal,
      undefined,
      options.willKeepBody ?? false,
    );
  } catch (error) {
    if (limit?.hasRunOut() === true) throw new ApiError(0, 'The server cannot be reached.');
    throw error;
  } finally {
    limit?.stop();
  }
  const answer: unknown = response.status === NO_CONTENT ? undefined : await response.json();
  noteAnswer(route, answer);
  return answer as Routes[R]['response'];
}

const PICTURE = /^image\/(?:jpeg|png)$/i;
const SOUND = /^audio\/(?:wav|x-wav|wave)$/i;

/**
The routes that answer a sound, not a picture: the same request, a different kind of bytes.
*/
const SOUND_ROUTES: ReadonlySet<string> = new Set(['POST /speech/say']);

/**
Calls a route that answers with bytes, through the same request as `api`
(credentials, the activity header, the kid lock and the parent's PIN pad,
the server's own sentence on a refusal), and returns them as a Blob. A picture
route (any method) answers a picture and a sound route (`SOUND_ROUTES`) a
sound; anything else comes back as an error, so a page of HTML or JSON is never
turned into a picture or played. A route with a body sends it as JSON:

    const picture = await apiBlob('GET /house/cameras/{id}/snapshot', { path: { id } });
*/
export async function apiBlob<R extends BytesRoute>(
  route: R,
  ...[input]: Omit<Routes[R], 'response'> extends { path: object }
    ? [input: Omit<Routes[R], 'response'>]
    : [input?: Omit<Routes[R], 'response'>]
): Promise<Blob> {
  if (!isOpenWhileLeaving(route)) throw new ApiError(0, 'The server cannot be reached.');
  const [method = 'GET', template = ''] = route.split(' ', 2);
  const sent: Sent = input ?? {};
  const isSound = SOUND_ROUTES.has(route);
  const response = await send(
    method,
    urlOf(template, sent),
    sent.body,
    isActive(route),
    true,
    undefined,
    isSound ? 'audio/wav' : 'image/*',
  );
  const type = response.headers.get('Content-Type')?.split(';', 1)[0]?.trim() ?? '';
  if (!(isSound ? SOUND : PICTURE).test(type))
    throw new ApiError(
      response.status,
      `The server did not send a ${isSound ? 'sound' : 'picture'}.`,
    );
  return response.blob();
}
