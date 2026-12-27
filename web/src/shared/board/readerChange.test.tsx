import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PageBar, Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { moduleList, notice, person, session, sun, themes } from '@/test/wireFixtures';
import { newQueryClient } from '@/lib/queryClient';
import { api } from '@/lib/api';
import type { Notice, NoticeList, Session } from '@/lib/wire';
import { startLeaving } from './leaving';
import { PinAsk } from './PinAsk';
import { Screen } from './Screen';
import { readHere } from './useHere';
import { useTileAnswer } from './settlingFixtures';
import { seenAs, useStartPin } from './useSession';

/**
No pause between a user's actions: under fake timers each pause waits on the
fake clock's next tick, and the actions themselves are the same.
*/
const user = userEvent.setup({ delay: null });

/**
Fi's and Alex's PIN pads beside the page, as any screen that asks them draws them.
*/
function Pad({ name, personId }: { name: string; personId: number }) {
  const start = useStartPin();
  return (
    <section aria-label={`${name}'s PIN`}>
      <PinAsk start={start} who={{ personId }} />
    </section>
  );
}

const parentsOnly: Notice = notice({
  id: 7,
  type: 'admin.pinDayFull',
  module: 'admin',
  subject: '2',
  kind: 'standing',
  level: 'urgent',
  title: 'Kitchen: 20 wrong PINs today',
  detail: 'PIN sign-in is locked on this screen.',
  count: 1,
  createdAt: '2026-12-14T08:00:00Z',
});

/**
What the server sends Fi alone: a notice for her and nobody else.
*/
const fiOnly: Notice = {
  ...parentsOnly,
  id: 8,
  type: 'goals.forFi',
  module: 'goals',
  subject: '3',
  title: 'Fi: your reading goal is nearly done',
  detail: '',
};

/**
How the server answers notices once the parent is gone: held back (the
refetch still running) or refused (the refetch failed). Either way the
parent's notice must not be on screen: a screen that only marked it stale
would still draw it. Or, for a wall a parent signs in to, nothing.
*/
type Afterwards = 'held' | 'fails' | 'none';

/**
A server that answers notices by reader, as #434 has it: a parent is sent
the parents-only notice and Fi hers; anyone else is answered as
`afterwards` says.
*/
type Who = 'parent' | 'fi' | 'wren' | 'wall';

function wallServer(afterwards: Afterwards, from: Who = 'parent') {
  const wall = {
    who: from,
    noticeReads: 0,
    sunReads: 0,
    // While set, a sign-out waits for `letGo`.
    isLeaveHeld: false,
    isLeaveAsked: false,
    letGo: (): void => undefined,
  };
  const sessions: Record<Who, Partial<Session>> = {
    parent: { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' },
    fi: { kind: 'pin', canAdmin: false, personId: 3, role: 'kid' },
    wren: { kind: 'pin', canAdmin: false, personId: 4, role: 'kid' },
    wall: {},
  };
  const sessionNow = () => session(sessions[wall.who]);
  stubApi({
    'GET /session': () => sessionNow(),
    'GET /themes': () => themes({ active: 'everyday', shown: '', themes: [] }),
    'GET /sun': () => {
      wall.sunReads += 1;
      return sun({
        configured: true,
        sunrise: '2026-12-14T07:14:00-06:00',
        sunset: '2026-12-14T16:35:00-06:00',
      });
    },
    'GET /modules': () => moduleList(),
    'GET /notices': () => {
      wall.noticeReads += 1;
      if (wall.who === 'parent') return { notices: [parentsOnly] };
      if (wall.who === 'fi') return { notices: [fiOnly] };
      if (afterwards === 'none') return { notices: [] };
      return afterwards === 'held'
        ? new Promise<NoticeList>(() => undefined)
        : refuse(500, 'internal error');
    },
    'GET /people': () => ({
      people: [
        person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
        person({ id: 3, name: 'Fi', color: '#9be7b8', role: 'kid', leftCount: 0 }),
        person({ id: 4, name: 'Wren', color: '#ffd59e', role: 'kid', leftCount: 0 }),
      ],
    }),
    'DELETE /session/pin': () => {
      const done = () => {
        wall.who = 'wall';
        return new Response(null, { status: 204 });
      };
      if (!wall.isLeaveHeld) return done();
      wall.isLeaveAsked = true;
      return new Promise<Response>((resolve) => {
        wall.letGo = () => {
          resolve(done());
        };
      });
    },
    'PUT /session/lock': ({ body }) => session({ isLocked: body.isLocked }),
    'POST /session/pin': ({ body }) => {
      if (body.personId === 3 && body.pin === '2580') wall.who = 'fi';
      else if (body.personId === 4 && body.pin === '1357') wall.who = 'wren';
      else if (body.personId === 1 && body.pin === '1234') wall.who = 'parent';
      else return refuse(401, 'Wrong PIN.');
      return sessionNow();
    },
  });
  return wall;
}

type Wall = ReturnType<typeof wallServer>;

/**
How long answers are kept: the tests' own client (never fresh) and the app's
(fresh for minutes). What a parent was sent must go at once with either.
*/
const times = [
  { times: 'answers never fresh', client: () => ({}) },
  { times: "the app's times", client: () => ({ client: newQueryClient() }) },
];

/**
Every way the person signed in stops being the reader: `from` is who was
signed in, `sent` what the server sent them alone.
*/
interface Way {
  name: string;
  from: Who;
  leave: (wall: Wall) => Promise<void>;
}

const sentTo: Partial<Record<Who, string>> = {
  parent: parentsOnly.title,
  fi: fiOnly.title,
};

async function pinRunsOut(wall: Wall) {
  // The server ends it on its clock; the screen hears at its next ask.
  wall.who = 'wall';
  await act(async () => {
    await vi.advanceTimersByTimeAsync(16_000);
  });
}

async function nobodyTouches() {
  // A wall signs every PIN out after its idle seconds (90 in the fixture).
  await act(async () => {
    await vi.advanceTimersByTimeAsync(91_000);
  });
}

async function tapPin(name: string, pin: string, by = user) {
  const pad = within(screen.getByRole('region', { name: `${name}'s PIN` }));
  for (const digit of pin) await by.click(pad.getByRole('button', { name: digit }));
  await by.click(pad.getByRole('button', { name: 'OK' }));
}

const ways: Way[] = [
  {
    name: 'a parent signs out',
    from: 'parent',
    leave: async () => {
      await user.click(screen.getByRole('button', { name: 'Done' }));
    },
  },
  { name: "a parent's PIN runs out", from: 'parent', leave: pinRunsOut },
  {
    name: 'a parent locks the screen',
    from: 'parent',
    leave: async () => {
      await user.click(screen.getByRole('button', { name: 'Lock this screen' }));
    },
  },
  { name: 'nobody touches the screen after a parent', from: 'parent', leave: nobodyTouches },
  {
    name: 'a kid signs in over a parent',
    from: 'parent',
    leave: async () => {
      await tapPin('Fi', '2580');
    },
  },
  { name: "a kid's PIN runs out", from: 'fi', leave: pinRunsOut },
  { name: 'nobody touches the screen after a kid', from: 'fi', leave: nobodyTouches },
  {
    name: 'a kid signs in over another kid',
    from: 'fi',
    leave: async () => {
      await tapPin('Wren', '1357');
    },
  },
];

/**
An answer nobody is drawing, sent to whoever was signed in: what a page they
saw a while ago would draw again from the cache.
*/
const unseen = ['money', 'budget', {}] as const;

/**
An answer the server marked as the same for every reader (`GET /sun`), and
one a hook built from it, which is not the answer the server sent.
*/
const sunKey = ['basics', 'sun'] as const;
const builtKey = ['basics', 'sun', 'built'] as const;

afterEach(() => {
  vi.useRealTimers();
});

describe('what someone was sent, once they are gone', () => {
  it.each(
    ways.flatMap((way) =>
      (['held', 'fails'] as const).flatMap((afterwards) =>
        times.map((time) => ({ ...way, afterwards, ...time })),
      ),
    ),
  )(
    'what was sent is gone when $name, the next answer $afterwards, with $times',
    async ({ from, leave, afterwards, client }) => {
      vi.useFakeTimers({ shouldAdvanceTime: true });
      const wall = wallServer(afterwards, from);
      const sent = sentTo[from] ?? '';
      const rendered = renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Text>Alex&apos;s page</Text>
          <Pad name="Fi" personId={3} />
          <Pad name="Wren" personId={4} />
        </Screen>,
        { route: '/today', ...client() },
      );
      expect(await screen.findByText(sent)).toBeVisible();
      rendered.client.setQueryData(unseen, { for: from });
      const sun = await rendered.client.query({
        queryKey: sunKey,
        queryFn: () => api('GET /sun'),
      });
      rendered.client.setQueryData(builtKey, { ...sun });
      const sunReads = wall.sunReads;
      const readsBefore = wall.noticeReads;
      await leave(wall);
      await waitFor(() => {
        expect(wall.noticeReads).toBeGreaterThan(readsBefore);
      });
      expect(wall.who).not.toBe(from);
      // Gone while the next answer is held, or after it failed: dropped, not merely stale.
      await waitFor(() => {
        expect(screen.queryByText(sent)).toBeNull();
      });
      if (sentTo[wall.who] === undefined) {
        expect(screen.queryByRole('region', { name: 'Alerts' })).toBeNull();
      }
      // And gone from the cache, where nothing was drawing it.
      expect(rendered.client.getQueryData(unseen)).toBeUndefined();
      // What is the same for every reader stays, and is not asked again;
      // what a hook built from it is not the server's answer, and goes.
      expect(rendered.client.getQueryData(sunKey)).toBe(sun);
      expect(rendered.client.getQueryData(builtKey)).toBeUndefined();
      expect(wall.sunReads).toBe(sunReads);
    },
  );
});

describe('a parent signing in', () => {
  it.each(times)(
    'sees what is for parents at once, though the wall had just asked, with $times',
    async ({ client }) => {
      const wall = wallServer('none');
      wall.who = 'wall';
      renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Text>Alex&apos;s page</Text>
          <Pad name="Alex" personId={1} />
        </Screen>,
        { route: '/today', ...client() },
      );
      await waitFor(() => {
        expect(wall.noticeReads).toBeGreaterThan(0);
      });
      expect(screen.queryByText('Kitchen: 20 wrong PINs today')).toBeNull();
      const pad = within(screen.getByRole('region', { name: "Alex's PIN" }));
      for (const digit of '1234') await user.click(pad.getByRole('button', { name: digit }));
      await user.click(pad.getByRole('button', { name: 'OK' }));
      expect(await screen.findByText('Kitchen: 20 wrong PINs today')).toBeVisible();
    },
  );

  it.each(times)(
    'keeps what is the same for everyone and drops what the wall was sent that nobody is drawing, with $times',
    async ({ client }) => {
      const wall = wallServer('none');
      wall.who = 'wall';
      const rendered = renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Pad name="Alex" personId={1} />
        </Screen>,
        { route: '/today', ...client() },
      );
      await waitFor(() => {
        expect(wall.noticeReads).toBeGreaterThan(0);
      });
      const sun = await rendered.client.query({
        queryKey: sunKey,
        queryFn: () => api('GET /sun'),
      });
      rendered.client.setQueryData(unseen, { for: 'wall' });
      await tapPin('Alex', '1234');
      // What the wall was sent and nobody is drawing is gone: a page opened
      // after the sign-in never draws it to Alex. What is drawn keeps its frame
      // (`settling.test.tsx`).
      expect(rendered.client.getQueryData(unseen)).toBeUndefined();
      expect(rendered.client.getQueryData(sunKey)).toBe(sun);
      expect(wall.sunReads).toBe(1);
    },
  );
});

describe('a sign-out', () => {
  it.each(times)(
    'asks for what is on the screen once, after the server agrees, with $times',
    async ({ client }) => {
      const wall = wallServer('none');
      renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Text>Alex&apos;s page</Text>
        </Screen>,
        { route: '/today', ...client() },
      );
      expect(await screen.findByText(parentsOnly.title)).toBeVisible();
      const before = wall.noticeReads;
      await user.click(screen.getByRole('button', { name: 'Done' }));
      await waitFor(() => {
        expect(wall.noticeReads).toBe(before + 1);
      });
      await act(async () => {
        await new Promise((done) => setTimeout(done, 300));
      });
      expect(wall.noticeReads).toBe(before + 1);
      expect(screen.queryByText(parentsOnly.title)).toBeNull();
    },
  );
});

describe('what answers while a sign-out is on its way', () => {
  it.each(times)(
    'is gone once the sign-out is over: it answered as the parent, with $times',
    async ({ client }) => {
      const wall = wallServer('none');
      wall.isLeaveHeld = true;
      const rendered = renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Text>Alex&apos;s page</Text>
        </Screen>,
        { route: '/today', ...client() },
      );
      expect(await screen.findByText(parentsOnly.title)).toBeVisible();
      // A sure sign-out (Done): the screen is nobody until the server agrees.
      let left: Promise<unknown> = Promise.resolve();
      act(() => {
        left = startLeaving(rendered.client);
      });
      await waitFor(() => {
        expect(wall.isLeaveAsked).toBe(true);
      });
      // The idle photos are still asked for while the sign-out waits, and the
      // server still honors the parent's cookie.
      const photos = ['idle', 'photos'] as const;
      // Kept as if a tile showed it, so only a drop can take it away.
      rendered.client.setQueryDefaults(photos, { gcTime: Infinity });
      act(() => {
        rendered.client.setQueryData(photos, { album: 'For the parents' });
      });
      await act(async () => {
        wall.letGo();
        await left;
      });
      expect(rendered.client.getQueryData(photos)).toBeUndefined();
    },
  );
});

/**
A tile drawing an answer the server gives by reader: the parent's numbers to the
parent, and nothing yet (held) to anyone else.
*/
function Numbers({ wall }: { wall: Wall }) {
  const found = useTileAnswer(() =>
    wall.who === 'parent'
      ? Promise.resolve("the parent's numbers")
      : new Promise<string>(() => undefined),
  );
  return <p>{found.data ?? 'waiting'}</p>;
}

describe('a kid signing in before a sign-out is confirmed', () => {
  it.each(times)('is never drawn what the parent was sent, with $times', async ({ client }) => {
    const wall = wallServer('none');
    wall.isLeaveHeld = true;
    const rendered = renderUi(
      <Screen active="/today" header={<PageBar title="Today" />}>
        <Text>Alex&apos;s page</Text>
        <Numbers wall={wall} />
        <Pad name="Fi" personId={3} />
      </Screen>,
      { route: '/today', ...client() },
    );
    expect(await screen.findByText(parentsOnly.title)).toBeVisible();
    expect(await screen.findByText("the parent's numbers")).toBeVisible();
    act(() => {
      void startLeaving(rendered.client);
    });
    await waitFor(() => {
      expect(wall.isLeaveAsked).toBe(true);
    });
    // Asked as the parent while the sign-out waits: the server still honors the cookie.
    const photos = ['idle', 'photos'] as const;
    rendered.client.setQueryDefaults(photos, { gcTime: Infinity });
    act(() => {
      rendered.client.setQueryData(photos, { album: 'For the parents' });
    });
    // A tile asks again while the sign-out waits: answered as the parent.
    await act(async () => {
      await rendered.client.refetchQueries({ queryKey: ['chores', 'today'] });
    });
    expect(await screen.findByText("the parent's numbers")).toBeVisible();
    // Fi signs in before the sign-out settles. That null is no bare wall:
    // nothing of the parent's stays drawn, not for one frame.
    // At a person's pace: what follows holds at the moment her tap is done.
    await tapPin('Fi', '2580', userEvent.setup());
    expect(rendered.client.getQueryData(photos)).toBeUndefined();
    expect(screen.queryByText(parentsOnly.title)).toBeNull();
    // A tile that is drawn held the parent's answer: it is gone too.
    expect(screen.queryByText("the parent's numbers")).toBeNull();
  });
});

describe('the same person with another role', () => {
  it.each([
    { name: 'a parent made a kid', role: 'kid' as const, isDropped: true },
    { name: 'the same parent', role: 'parent' as const, isDropped: false },
  ])('$name: what they were sent is dropped $isDropped', ({ role, isDropped }) => {
    const client = newQueryClient();
    seenAs(client, session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }));
    client.setQueryData(['notices', 'list'], ['for a parent']);
    seenAs(client, session({ kind: 'pin', canAdmin: false, personId: 1, role }));
    expect(client.getQueryData(['notices', 'list'])).toEqual(
      isDropped ? undefined : ['for a parent'],
    );
  });
});

describe("a kid's PIN running out", () => {
  it.each(times)(
    'leaves nothing of theirs on the screen or for whoever is next, with $times',
    async ({ client }) => {
      vi.useFakeTimers({ shouldAdvanceTime: true });
      const wall = wallServer('held', 'wall');
      const rendered = renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Text>Alex&apos;s page</Text>
          <Pad name="Wren" personId={4} />
        </Screen>,
        { route: '/today', ...client() },
      );
      // Fi signs in by her face, so the screen holds that it opened her session.
      const dock = within(await screen.findByRole('navigation', { name: 'Screens' }));
      await user.click(await dock.findByRole('button', { name: 'Fi' }));
      const pad = await screen.findByRole('dialog', { name: "Fi's PIN" });
      for (const digit of '2580')
        await user.click(within(pad).getByRole('button', { name: digit }));
      await user.click(within(pad).getByRole('button', { name: 'OK' }));
      expect(await screen.findByText(fiOnly.title)).toBeVisible();
      expect(readHere().openedForId).toBe(3);
      rendered.client.setQueryData(unseen, { for: 'fi' });
      await pinRunsOut(wall);
      // Her answers are gone, drawn or not, and the screen no longer holds her.
      await waitFor(() => {
        expect(screen.queryByText(fiOnly.title)).toBeNull();
      });
      expect(rendered.client.getQueryData(unseen)).toBeUndefined();
      expect(readHere()).toMatchObject({
        openedForId: undefined,
        actingForId: undefined,
        faceKidId: undefined,
      });
      expect(dock.queryByRole('button', { name: 'Signed in: Fi' })).toBeNull();
      // Wren next, her own answer still on its way: nothing of Fi's shows meanwhile.
      await tapPin('Wren', '1357');
      await waitFor(() => {
        expect(wall.who).toBe('wren');
      });
      expect(await dock.findByRole('button', { name: 'Signed in: Wren' })).toBeVisible();
      expect(screen.queryByText(fiOnly.title)).toBeNull();
      expect(rendered.client.getQueryData(unseen)).toBeUndefined();
    },
  );
});
