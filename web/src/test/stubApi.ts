import { vi } from 'vitest';
import type { Route } from '@/lib/api';
import type { BytesRoute, Routes } from '@/lib/routes';

/**
Every route a test may answer: JSON routes and bytes routes, whose answer is a `Blob`.
*/
type Served = Route | BytesRoute;

/**
What a stubbed route is handed: the parts of the address it was called
with, its query, the headers it carried, and the body that was sent, typed
as the route's body.
*/
interface Asked<R extends Served> {
  path: Readonly<Record<string, string>>;
  query: URLSearchParams;
  headers: Headers;
  body: Routes[R] extends { body: infer Body } ? Body : undefined;
}

/**
One handler per route the test's server answers, keyed like `api()`:
"GET /people", "DELETE /people/{id}". A handler returns what the route
answers, typed from the server, or a `Response` when it says no (`refuse`),
or a promise of either for an answer the test holds back.
*/
type Answer<R extends Served> = Routes[R]['response'] | Response;
export type Stubs = {
  [R in Served]?: (asked: Asked<R>) => Answer<R> | Promise<Answer<R>>;
};

const PREFIX = '/api/v1';

function holes(route: string): number {
  return route.split('{').length - 1;
}

function matcher(template: string): RegExp {
  const pattern = template.replaceAll(/\{(\w+)\}/g, '(?<$1>[^/]+)');
  return new RegExp(`^${PREFIX}${pattern}$`);
}

/**
A stub's answer, held back or not, as the response fetch gives.
*/
async function asResponse(pending: unknown): Promise<Response> {
  const answer: unknown = await pending;
  if (answer instanceof Response) return answer;
  // A bytes route answers with a Blob: its own type is the content type.
  if (answer instanceof Blob)
    return new Response(answer, { headers: { 'Content-Type': answer.type } });
  return answer === undefined ? new Response(null, { status: 204 }) : Response.json(answer);
}

const seen: string[] = [];

/**
Every request the stub server has been asked since `stubApi` last ran, as
"METHOD /path?query", in the order they came. A test of how often a page asks
counts these.
*/
export function requestsSeen(): readonly string[] {
  return seen;
}

/**
Stands in for the server. The keys are the generated route table's, so a
stub for a route that does not exist, or an answer of the wrong shape, does
not compile. A request no stub answers fails the test by name, so a screen
cannot quietly call something the test did not expect.
*/
export function stubApi(stubs: Stubs) {
  seen.length = 0;
  // The most specific route first (fewest {} parts), so "PUT /jobs/order"
  // is tried before "PUT /jobs/{id}" however the stubs were listed.
  const routes = Object.entries(stubs)
    .toSorted(([a], [b]) => holes(a) - holes(b))
    .map(([route, handler]) => {
      const [method = 'GET', template = ''] = route.split(' ', 2);
      return {
        method,
        matches: matcher(template),
        handler: handler as (asked: unknown) => unknown,
      };
    });
  const fetchStub = (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(input instanceof Request ? input.url : String(input), 'http://localhost');
    const method = init?.method ?? 'GET';
    seen.push(`${method} ${url.pathname}${url.search}`);
    for (const route of routes) {
      const found = route.method === method ? route.matches.exec(url.pathname) : null;
      if (!found) continue;
      const path: Record<string, string> = {};
      const parts = Object.entries(found.groups ?? {});
      for (const [name, value] of parts) {
        path[name] = decodeURIComponent(value);
      }
      const body: unknown = typeof init?.body === 'string' ? JSON.parse(init.body) : undefined;
      const headers = new Headers(init?.headers);
      return asResponse(route.handler({ path, query: url.searchParams, headers, body }));
    }
    throw new Error(`unexpected request: ${method} ${url.pathname}`);
  };
  vi.stubGlobal('fetch', fetchStub);
}

/**
The server saying no: a status and the sentence it gives, in the shape every
error from the API has. `refuse(409, 'Still in use')`.
*/
export function refuse(status: number, detail: string, more: object = {}): Response {
  return Response.json({ title: 'Refused', status, detail, ...more }, { status });
}
