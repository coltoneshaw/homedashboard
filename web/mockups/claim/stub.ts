import { personList, session } from '@/test/wireFixtures';

/**
Stands in for the server: a parent signed in, for Admin. Screens A and B
read nothing from it.
*/
export function stubServer() {
  const answers: Record<string, unknown> = {
    '/api/v1/session': session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
    '/api/v1/people': personList(),
    '/api/v1/themes': { active: 'everyday', shown: '', themes: [] },
    '/api/v1/modules': { modules: [] },
    '/api/v1/notices': { notices: [] },
  };
  window.fetch = (input) => {
    const url = new URL(input instanceof Request ? input.url : String(input), location.href);
    const found = answers[url.pathname];
    if (found === undefined) return Promise.resolve(new Response('{}', { status: 404 }));
    return Promise.resolve(Response.json(found));
  };
}
