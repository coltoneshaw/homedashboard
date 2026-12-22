import { moneyKid, personList, session } from '@/test/wireFixtures';
import { budget } from './sample';

/**
Stands in for the server in the browser: the same few answers the tests give.
*/
export function stubServer() {
  const answers: Record<string, unknown> = {
    '/api/v1/session': session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
    '/api/v1/people': personList(),
    '/api/v1/themes': { active: 'everyday', shown: '', themes: [] },
    '/api/v1/modules': { modules: [] },
    '/api/v1/notices': { notices: [] },
    '/api/v1/money/budget': budget,
    '/api/v1/money/kid': moneyKid({
      spending: {
        left: 55,
        words: 'Room to spare',
        buysThisWeek: 2,
        buysByDay: [1, 0, 1, 0, 0, 0, 0],
        keptByMonth: [
          { month: '2026-07-01', percent: 10 },
          { month: '2026-08-01', percent: 0 },
          { month: '2026-09-01', percent: 25 },
          { month: '2026-10-01', percent: 30 },
          { month: '2026-11-01', percent: 40 },
        ],
      },
      gone: 65,
    }),
  };
  window.fetch = (input) => {
    const url = new URL(input instanceof Request ? input.url : String(input), location.href);
    const found = answers[url.pathname];
    if (found === undefined) return Promise.resolve(new Response('{}', { status: 404 }));
    return Promise.resolve(Response.json(found));
  };
}
