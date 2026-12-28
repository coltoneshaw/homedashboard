import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { choreItem, choreJob, session } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { choresModule } from '../module';

type Who = 'parent' | 'kid' | 'wall' | 'nobody';

// In the seed family Jo is 2, Fi is 3 and Wren is 4; Fi and Wren are kids.
function show(defaults: readonly Placement[], who: Who, api = choresStubs(), personId?: number) {
  function Harness() {
    return <BoardPage board="tilehost" title="Host" defaults={defaults} />;
  }
  const host = defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [{ path: '/host', Component: Harness }],
  });
  return renderModule(host, {
    at: '/host',
    beside: [choresModule],
    api,
    who,
    ...(personId !== undefined && { personId }),
  });
}

const person = (personId: number): Placement => ({
  id: `chores.person:${String(personId)}`,
  widget: 'chores.person',
  size: '2x1',
  settings: { personId },
});
const grabs: Placement = { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' };

describe('the + job button', () => {
  it.each<{ who: Who; personId?: number; sees: boolean }>([
    { who: 'parent', sees: true },
    { who: 'kid', personId: 3, sees: false },
    { who: 'wall', sees: true },
    { who: 'nobody', sees: false },
  ])('is drawn for $who: $sees', async ({ who, personId, sees }) => {
    show([person(3), grabs], who, choresStubs(), personId);
    expect(await screen.findByRole('heading', { name: 'Fi' })).toBeVisible();
    expect(screen.queryAllByRole('button', { name: /^Add a job / })).toHaveLength(sees ? 2 : 0);
  });

  it("appears when a kid's PIN runs out on screen and the wall is bare again", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true, toFake: ['setTimeout', 'setInterval'] });
    try {
      let isSignedIn = true;
      show([person(3)], 'kid', {
        ...choresStubs(),
        'GET /session': () =>
          session(
            isSignedIn
              ? { kind: 'pin', canAdmin: false, personId: 3, role: 'kid' }
              : { kind: 'device', canAdmin: false },
          ),
      });
      expect(await screen.findByRole('heading', { name: 'Fi' })).toBeVisible();
      expect(screen.queryByRole('button', { name: 'Add a job for Fi' })).toBeNull();
      isSignedIn = false;
      // The session is asked again every 15 seconds while a PIN is at the screen.
      await vi.advanceTimersByTimeAsync(16_000);
      expect(await screen.findByRole('button', { name: 'Add a job for Fi' })).toBeVisible();
    } finally {
      vi.useRealTimers();
    }
  });

  it('opens the form for that person, and for anyone on Up for grabs', async () => {
    show([person(3), grabs], 'parent');
    await userEvent.click(await screen.findByRole('button', { name: 'Add a job for Fi' }));
    let dialog = await screen.findByRole('dialog', { name: 'Add job' });
    expect(within(dialog).getByLabelText('Who')).toHaveDisplayValue('Fi');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add a job anyone can do' }));
    dialog = await screen.findByRole('dialog', { name: 'Add job' });
    expect(within(dialog).getByLabelText('Who')).toHaveDisplayValue('Anyone');
  });

  it.each<{ from: string; tiles: Placement[]; open: string; body: object; hasPerson: boolean }>([
    {
      from: "Fi's tile",
      tiles: [person(3)],
      open: 'Add a job for Fi',
      body: { personId: 3 },
      hasPerson: true,
    },
    {
      from: 'Up for grabs',
      tiles: [grabs],
      open: 'Add a job anyone can do',
      body: {},
      hasPerson: false,
    },
  ])(
    'adds the job from $from through the server and closes',
    async ({ tiles, open, body, hasPerson }) => {
      const post = vi.fn((_request: { body: unknown }) =>
        choreJob({ id: 99, title: 'Wash the car' }),
      );
      show(tiles, 'parent', { ...choresStubs(), 'POST /chores/jobs': post });
      await userEvent.click(await screen.findByRole('button', { name: open }));
      const dialog = await screen.findByRole('dialog', { name: 'Add job' });
      await userEvent.type(within(dialog).getByRole('textbox', { name: /Job/ }), 'Wash the car');
      await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
      expect(post).toHaveBeenCalledOnce();
      const sent = post.mock.calls[0]?.[0].body;
      expect(sent).toMatchObject({ title: 'Wash the car', ...body });
      if (!hasPerson) expect(sent).not.toHaveProperty('personId');
      expect(screen.queryByRole('dialog', { name: 'Add job' })).toBeNull();
    },
  );

  it.each([
    { status: 422, sentence: 'That job is already on the list.', more: {} },
    { status: 403, sentence: 'Only a parent can add a job.', more: { code: 'parent_needed' } },
  ])(
    'shows the sentence and keeps the title when the server says $status',
    async ({ status, sentence, more }) => {
      show([person(3)], 'parent', {
        ...choresStubs(),
        'POST /chores/jobs': () => refuse(status, sentence, more),
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Add a job for Fi' }));
      const dialog = await screen.findByRole('dialog', { name: 'Add job' });
      await userEvent.type(within(dialog).getByRole('textbox', { name: /Job/ }), 'Feed the cat');
      await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
      expect(await within(dialog).findByText(sentence)).toBeVisible();
      expect(within(dialog).getByRole('textbox', { name: /Job/ })).toHaveValue('Feed the cat');
    },
  );
});

// The server wants a parent's PIN for the save: at a bare wall, or when the
// parent's sign-in ran out while the form was open. Alex's PIN is 4821.
function lapsed(who: Who = 'parent') {
  const sent: (string | null)[] = [];
  // Once a right PIN saves it, the board has the job on Fi's tile.
  let isSaved = false;
  const { board } = choresHousehold();
  const withJob = () =>
    isSaved
      ? {
          ...board,
          people: board.people.map((each) =>
            each.personId === 3
              ? { ...each, jobs: [...each.jobs, choreItem({ id: 99, title: 'Brush the dog' })] }
              : each,
          ),
        }
      : board;
  const post = ({ headers }: { headers: Headers }) => {
    const pin = headers.get('X-Parent-Pin');
    sent.push(pin);
    if (pin === null) return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
    if (pin === '4821') {
      isSaved = true;
      return choreJob({ id: 99, title: 'Brush the dog' });
    }
    return pin === '9999'
      ? Response.json(
          { status: 429, detail: 'Too many wrong PINs. Try again in 5 minutes.' },
          { status: 429, headers: { 'Retry-After': '300' } },
        )
      : refuse(401, 'Wrong PIN. 3 tries left.');
  };
  show([person(3)], who, { ...choresStubs(), 'GET /chores': withJob, 'POST /chores/jobs': post });
  return sent;
}

async function save() {
  await userEvent.click(await screen.findByRole('button', { name: 'Add a job for Fi' }));
  const form = await screen.findByRole('dialog', { name: 'Add job' });
  await userEvent.type(within(form).getByRole('textbox', { name: /Job/ }), 'Brush the dog');
  await userEvent.click(within(form).getByRole('button', { name: 'Save' }));
  return { form, pad: await screen.findByRole('dialog', { name: "A parent's PIN" }) };
}

async function tap(pad: HTMLElement, pin: string) {
  for (const digit of pin) {
    await userEvent.click(within(pad).getByRole('button', { name: digit }));
  }
  await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
}

const asking: { at: string; who: Who }[] = [
  { at: 'a bare wall', who: 'wall' },
  { at: "a parent's lapsed sign-in", who: 'parent' },
];

describe("the + job button, when the server wants a parent's PIN", () => {
  it.each(
    asking.flatMap((place) => [
      { ...place, typed: ['4821'], sent: [null, '4821'] },
      { ...place, typed: ['1111', '4821'], sent: [null, '1111', '4821'] },
    ]),
  )(
    'at $at: asks for it, sends the job once more with it, and closes: $typed',
    async ({ who, typed, sent }) => {
      const requests = lapsed(who);
      const { pad } = await save();
      for (const pin of typed) {
        await tap(pad, pin);
        if (pin !== '4821')
          expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
      }
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: 'Add job' })).toBeNull();
      });
      expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).toBeNull();
      expect(requests).toEqual(sent);
      expect(await screen.findByText('Brush the dog')).toBeVisible();
    },
  );

  it.each(
    asking.flatMap((place) => [
      { ...place, name: 'closed', typed: '', sentence: undefined },
      {
        ...place,
        name: 'locked out',
        typed: '9999',
        sentence: 'Too many wrong PINs. Try again in 5 minutes.',
      },
    ]),
  )(
    'at $at, $name: the form says nothing and keeps the title',
    async ({ who, typed, sentence }) => {
      const requests = lapsed(who);
      const { form, pad } = await save();
      if (sentence !== undefined) {
        await tap(pad, typed);
        expect(await within(pad).findByText(sentence)).toBeVisible();
        expect(within(pad).queryByRole('button', { name: '4' })).toBeNull();
      }
      if (sentence === undefined) {
        // The pad's cross is named Close, like the button in its form.
        const cross = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
        if (!cross) throw new Error('the pad has no cross');
        await userEvent.click(cross);
      } else await userEvent.click(within(pad).getByText('Close'));
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).toBeNull();
      });
      expect(within(form).queryByText('This needs a parent.')).toBeNull();
      expect(within(form).getByRole('textbox', { name: /Job/ })).toHaveValue('Brush the dog');
      expect(requests).toEqual(typed === '' ? [null] : [null, typed]);
    },
  );
});

describe('a wrong PIN, then Cancel', () => {
  it.each(asking)(
    "at $at: says the server's words, saves nothing and keeps the title",
    async ({ who }) => {
      const requests = lapsed(who);
      const { form, pad } = await save();
      await tap(pad, '1111');
      expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
      const cross = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
      if (!cross) throw new Error('the pad has no cross');
      await userEvent.click(cross);
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).toBeNull();
      });
      expect(within(form).getByRole('textbox', { name: /Job/ })).toHaveValue('Brush the dog');
      // Two tries, neither saved: no right PIN was ever sent.
      expect(requests).toEqual([null, '1111']);
      expect(screen.queryByText('Brush the dog')).toBeNull();
    },
  );
});

// The name always links; whether the reader may open the page is the server's to say.
describe('a name on a person tile', () => {
  it.each<{ who: Who; personId?: number; tile: number }>([
    { who: 'parent', tile: 3 },
    { who: 'parent', tile: 4 },
    { who: 'kid', personId: 3, tile: 3 },
    { who: 'kid', personId: 3, tile: 4 },
    { who: 'wall', tile: 3 },
    { who: 'nobody', tile: 3 },
  ])('$who ($personId) on tile $tile links to the person', async ({ who, personId, tile }) => {
    show([person(tile)], who, choresStubs(), personId);
    const name = tile === 3 ? 'Fi' : 'Wren';
    expect(await screen.findByRole('heading', { name })).toBeVisible();
    expect(screen.getByRole('link', { name })).toHaveAttribute('href', `/me/${String(tile)}`);
  });
});

describe("the form's stars", () => {
  it.each<{ who: Who; defaultStars: number }>([
    { who: 'parent', defaultStars: 3 },
    { who: 'wall', defaultStars: 2 },
  ])(
    'start at the board default for $who: $defaultStars, with no call for the star rules',
    async ({ who, defaultStars }) => {
      const asked: string[] = [];
      const { board } = choresHousehold();
      show([person(3)], who, {
        ...choresStubs(),
        'GET /chores': () => ({ ...board, defaultStars }),
        'GET /stars/rules': () => {
          asked.push('rules');
          return refuse(403, 'Parents only.');
        },
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Add a job for Fi' }));
      const form = await screen.findByRole('dialog', { name: 'Add job' });
      await waitFor(() => {
        expect(within(form).getByRole('textbox', { name: 'Stars' })).toHaveValue(
          String(defaultStars),
        );
      });
      expect(asked).toEqual([]);
    },
  );
});
