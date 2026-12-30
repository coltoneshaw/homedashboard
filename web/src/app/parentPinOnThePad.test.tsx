import { act, screen, waitFor, waitForElementToBeRemoved, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { api } from '@/lib/api';
import { parentAskHolders } from '@/lib/parentPin';
import { newQueryClient } from '@/lib/queryClient';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { freeDay } from '@/test/mealsPlan';
import {
  apiToken,
  apiTokenCreated,
  board,
  idlePhotos,
  groceryList,
  groceryLists,
  mealPlan,
  mealRecipeList,
  mealRecipeSummary,
  mealStockList,
  mealUnplannedDay,
  moduleList,
  notice,
  personList,
  session,
  sounds,
  themes,
} from '@/test/wireFixtures';
import { addDays } from '@/lib/dates';
import type { MealPlanDay, Session } from '@/lib/wire';
import { App } from './App';
import { modules } from './modules';

const PIN = '1234';
const TODAY = '2026-12-14';
const FOR_PARENTS = 'Only for parents';
const SENTENCE = 'That PIN is not right.';

type Who = 'bare' | 'parent' | 'kid';

const asWho = (who: Who, isLocked: boolean): Session => {
  if (who === 'parent') {
    return session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent', isLocked });
  }
  if (who === 'kid') {
    return session({ kind: 'pin', personId: 3, role: 'kid', isLocked });
  }
  return session({ isLocked });
};

/**
A wall as the server treats it once #587 is in: a right parent's PIN on a
write at a bare, unlocked screen signs that parent in (and nobody else is
signed in by it); with a kid here, or on a locked screen, it covers that one
write. A signed-in parent passes an ordinary save, but the three every-time
routes always ask.
*/
function serve(start: { who: Who; isLocked?: boolean }) {
  const server = { who: start.who, isLocked: start.isLocked ?? false };
  const plan = new Map<string, MealPlanDay>();
  const reads = { plan: 0 };
  // Answered by the server stub itself, so the test waits on what happened, never on a clock.
  let planWasRead: (() => void) | undefined;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
  const firstPlanRead = new Promise<void>((resolve) => {
    planWasRead = resolve;
  });
  const sent: { route: string; pin: string | null; body: string }[] = [];
  const waiting: { count: number; resolve: () => void }[] = [];
  const record = (entry: (typeof sent)[number]) => {
    sent.push(entry);
    for (const each of waiting) if (sent.length >= each.count) each.resolve();
  };
  // Resolves once this many writes have reached the server.
  const sentCount = (count: number) =>
    new Promise<void>((resolve) => {
      if (sent.length >= count) resolve();
      else waiting.push({ count, resolve });
    });
  stubApi({
    'GET /session': () => asWho(server.who, server.isLocked),
    'GET /modules': () =>
      moduleList({
        modules: modules.map((module) => ({
          id: module.id,
          name: module.name,
          about: '',
          isEnabled: true,
          isCore: true,
          pages: (module.routes ?? []).map((each) => each.path),
        })),
      }),
    'GET /people': () => personList(),
    'GET /themes': () => themes({ themes: [] }),
    // What only a signed-in parent is sent, on a topic the write does not tell.
    'GET /notices': () => ({
      notices:
        server.who === 'parent'
          ? [
              notice({
                id: 1,
                type: 'test',
                module: 'meals',
                subject: '1',
                kind: 'event',
                level: 'attention',
                title: FOR_PARENTS,
                detail: '',
                count: 1,
                createdAt: '2026-12-14T16:00:00Z',
              }),
            ]
          : [],
    }),
    'GET /idle/photos': () => idlePhotos({ state: 'notFound', photos: [] }),
    // What the shell and the meals board read on their own. Answered, so no
    // query fails and is drawn again while the test waits.
    'GET /integrations/states': () => ({ states: [] }),
    'GET /calendar/sounds': () => sounds(),
    'GET /made-boards': () => ({ boards: [] }),
    'GET /boards/{key}': ({ path }) => board({ key: path['key'] ?? 'meals' }),
    'GET /lists': () => groceryLists(),
    'GET /lists/{id}': () => groceryList(),
    'GET /meals/stock': () => mealStockList(),
    // Kid lock's own pad: a parent is signed in for the change, then out again.
    'POST /session/pin': () => {
      server.who = 'parent';
      return asWho('parent', true);
    },
    'DELETE /session/pin': () => {
      server.who = 'bare';
      return new Response(null, { status: 204 });
    },
    'GET /meals/plan': ({ query }) => {
      reads.plan += 1;
      planWasRead?.();
      return mealPlan({
        days: Array.from({ length: 7 }, (_, offset) => {
          const date = addDays(query.get('from') ?? TODAY, offset);
          return plan.get(date) ?? mealUnplannedDay(date);
        }),
      });
    },
    'GET /meals/recipes': () =>
      mealRecipeList({ recipes: [mealRecipeSummary({ id: 2, title: 'Chicken fajitas' })] }),
    'PUT /meals/plan/{date}': ({ path, headers, body }) => {
      const pin = headers.get('X-Parent-Pin');
      record({ route: 'plan', pin, body: JSON.stringify(body) });
      if (pin !== null && pin !== PIN) return refuse(403, SENTENCE);
      if (pin === null && server.who !== 'parent') {
        return server.isLocked
          ? refuse(423, "This screen is locked. It needs a parent's PIN.")
          : refuse(403, 'This needs a parent.', { type: 'parent_needed' });
      }
      // The pad at a bare, unlocked screen signs the parent in.
      if (pin !== null && server.who === 'bare' && !server.isLocked) server.who = 'parent';
      const date = path['date'] ?? '';
      const day: MealPlanDay = { ...freeDay('Chicken fajitas'), date };
      plan.set(date, day);
      return day;
    },
    // The every-time routes ask even a signed-in parent.
    'PUT /people/{id}/pin': ({ headers, body }) => {
      const pin = headers.get('X-Parent-Pin');
      record({ route: 'person pin', pin, body: JSON.stringify(body) });
      return pin === null
        ? refuse(403, 'This needs a parent.', { type: 'parent_needed' })
        : undefined;
    },
    'DELETE /people/{id}/pin': ({ headers }) => {
      const pin = headers.get('X-Parent-Pin');
      record({ route: 'clear pin', pin, body: '' });
      return pin === null
        ? refuse(403, 'This needs a parent.', { type: 'parent_needed' })
        : undefined;
    },
    'POST /tokens': ({ headers, body }) => {
      const pin = headers.get('X-Parent-Pin');
      record({ route: 'token', pin, body: JSON.stringify(body) });
      return pin === null
        ? refuse(403, 'This needs a parent.', { type: 'parent_needed' })
        : apiTokenCreated({
            token: apiToken({ id: 1, name: 'x', scope: 'read', createdAt: '2026-12-14T12:00:00Z' }),
            secret: 'hd_x',
          });
    },
  });
  // The app's own query times: a tile drawn late takes the plan from the
  // cache, as on the wall, rather than reading it again.
  const { client } = renderUi(<App />, { route: '/meals', client: newQueryClient() });
  return { sent, server, reads, firstPlanRead, sentCount, client };
}

// The waits below look for cheap things (text, one dialog) and ask for roles
// once what they need is drawn. A role query over the whole wall, run again on
// every change while it waits, is what ran past the time limit on a busy box.
const user = userEvent.setup();

async function planDinner() {
  await screen.findAllByText('Not planned yet');
  const buttons = screen.getAllByRole('button', { name: 'Pick a dinner' });
  await user.click(buttons[0] ?? document.body);
  const picker = await screen.findByRole('dialog', { name: /^Pick a dinner for/ });
  await user.click(within(picker).getByRole('button', { name: /Chicken fajitas/ }));
}

// The dock's Done, once its word is drawn.
const findDone = async () => {
  await screen.findByText('Done');
  return screen.getByRole('button', { name: 'Done' });
};

const findPad = () => screen.findByRole('dialog', { name: "A parent's PIN" });

async function tap(pin: string) {
  const pad = await findPad();
  // The digits are drawn with the pad.
  for (const digit of pin) await user.click(within(pad).getByRole('button', { name: digit }));
  await user.click(within(pad).getByRole('button', { name: 'OK' }));
}

const padIsGone = async () => {
  const pad = screen.queryByRole('dialog', { name: "A parent's PIN" });
  if (pad) await waitForElementToBeRemoved(pad);
};

const write = () =>
  api('PUT /meals/plan/{date}', { path: { date: TODAY }, body: { title: 'Soup' } });

describe("a parent's PIN on the pad", () => {
  it('signs a parent in at a bare wall, and the next write needs no pad', async () => {
    const { sent, sentCount } = serve({ who: 'bare' });
    await planDinner();
    expect(screen.queryByText(FOR_PARENTS)).not.toBeInTheDocument();
    await tap(PIN);
    await padIsGone();
    // The dock shows the parent's face and Done with no reload, and what the
    // server sends a parent is drawn: the bare wall's answers were fetched again.
    expect(await findDone()).toBeVisible();
    const dock = within(screen.getByRole('navigation', { name: 'Screens' }));
    expect(dock.getByRole('button', { name: 'Signed in: Alex' })).toBeVisible();
    expect(await screen.findByText(FOR_PARENTS)).toBeVisible();
    // The next write goes out with no pad: the picker was shown above.
    await act(() => write());
    await sentCount(3);
    expect(sent.map((each) => each.pin)).toEqual([null, PIN, null]);
    expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).not.toBeInTheDocument();
  });

  it('covers one write with a kid signed in, and the kid stays; the next write asks again', async () => {
    const { sent, server, reads, firstPlanRead, client } = serve({ who: 'kid' });
    await findDone();
    // The plan was read and is drawn, and nothing else is on its way: what the
    // screen holds is in before reads are counted.
    await firstPlanRead;
    await screen.findAllByText('Not planned yet');
    await waitFor(() => {
      expect(client.isFetching()).toBe(0);
    });
    const planReads = reads.plan;
    for (const pins of [
      [null, PIN],
      [null, PIN, null, PIN],
    ]) {
      let done: Promise<unknown> = Promise.resolve();
      act(() => {
        done = write();
      });
      await tap(PIN);
      await done;
      expect(sent.map((each) => each.pin)).toEqual(pins);
    }
    // Nobody was signed in by the pad: the kid is still the reader, still
    // here, and what the screen holds was not fetched again.
    expect(server.who).toBe('kid');
    expect(screen.getByRole('button', { name: 'Done' })).toBeVisible();
    expect(reads.plan).toBe(planReads);
  });

  it('on a kid-locked screen covers one write, and the next asks again', async () => {
    const { sent, sentCount } = serve({ who: 'bare', isLocked: true });
    await planDinner();
    await tap(PIN);
    await sentCount(2);
    expect(sent.map((each) => each.pin)).toEqual([null, null]);
    await planDinner();
    expect(
      await screen.findByRole('dialog', {
        name: "A parent's PIN",
      }),
    ).toBeVisible();
  });

  it("shows the server's sentence for a wrong PIN and signs nobody in", async () => {
    const { sent } = serve({ who: 'bare' });
    await planDinner();
    await tap('9999');
    const pad = within(await screen.findByRole('dialog', { name: "A parent's PIN" }));
    expect(await pad.findByText(SENTENCE)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
    expect(sent.map((each) => each.pin)).toEqual([null, '9999']);
  });

  it('sends the PIN in the header only', async () => {
    const { sent } = serve({ who: 'bare' });
    await planDinner();
    await tap(PIN);
    await padIsGone();
    for (const each of sent) expect(each.body).not.toContain(PIN);
  });
});

describe('a signed-in parent is still asked on the every-time routes', () => {
  const calls = [
    {
      name: "setting a person's PIN",
      route: 'person pin',
      run: () => api('PUT /people/{id}/pin', { path: { id: 2 }, body: { pin: '4321' } }),
    },
    {
      name: "clearing a person's PIN",
      route: 'clear pin',
      run: () => api('DELETE /people/{id}/pin', { path: { id: 2 } }),
    },
    {
      name: 'making an API token',
      route: 'token',
      run: () => api('POST /tokens', { body: { name: 'x', scope: 'read' } }),
    },
  ];
  it.each(calls)('$name', async ({ route, run }) => {
    const { sent } = serve({ who: 'parent' });
    await findDone();
    await waitFor(() => {
      expect(parentAskHolders()).toBe(1);
    });
    let done: Promise<unknown> = Promise.resolve();
    act(() => {
      done = run();
    });
    await tap(PIN);
    await done;
    expect(sent.filter((each) => each.route === route).map((each) => each.pin)).toEqual([
      null,
      PIN,
    ]);
  });
});
