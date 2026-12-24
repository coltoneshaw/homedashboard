import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { choreItem, choreTickResult, session } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { choresModule } from '../module';

type Who = 'parent' | 'kid' | 'wall' | 'nobody';
type Api = ReturnType<typeof choresStubs>;

interface Shown {
  who?: Who;
  personId?: number;
  /**
  Whose page the tile is on.
  */
  page?: number;
  api?: Api;
}

// In the seed family Jo is 2, Fi is 3 and Wren is 4; Fi and Wren are kids.
function show({ who = 'parent', personId, page, api = choresStubs() }: Shown = {}) {
  function Harness() {
    return (
      <BoardPage
        board="tilehost"
        title="Host"
        {...(page !== undefined && { personId: page })}
        defaults={[{ id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' }]}
      />
    );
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

/**
The household's board with its grabs replaced.
*/
const withGrabs = (grabs: ReturnType<typeof choreItem>[]) => ({
  ...choresStubs(),
  'GET /chores': () => ({ ...choresHousehold().board, grabs }),
});

function takes(bodies: unknown[]): Api {
  return {
    ...choresStubs(),
    'PUT /chores/jobs/{id}/done': ({ body }) => {
      bodies.push(body);
      return choreTickResult();
    },
  };
}

describe('Up for grabs', () => {
  it.each<{ who: Who; personId?: number }>([
    { who: 'parent' },
    { who: 'wall' },
    { who: 'kid', personId: 3 },
  ])('says its name with no "Anyone" beside it, for a $who', async ({ who, personId }) => {
    show({ who, ...(personId !== undefined && { personId }) });
    expect(await screen.findByRole('checkbox', { name: /Return the library books/ })).toBeVisible();
    expect(screen.getByText('Up for grabs')).toBeVisible();
    expect(screen.queryByText('Anyone')).toBeNull();
  });

  it("shows a grab with its stars and the server's due day", async () => {
    show();
    expect(await screen.findByRole('checkbox', { name: /Return the library books/ })).toBeVisible();
    expect(screen.getByText('3 ★')).toBeVisible();
    expect(screen.getByText(/^Due /)).toBeVisible();
  });

  it.each<{ name: string; items: ReturnType<typeof choreItem>[]; words: string }>([
    {
      name: 'a job due today',
      items: [choreItem({ id: 1, title: 'Wipe the door', due: 'today' })],
      words: 'Due today',
    },
    {
      name: 'a job due later this week',
      items: [choreItem({ id: 1, title: 'Wipe the door', due: 'later', dueOn: '2026-12-25' })],
      words: 'By Friday',
    },
    {
      name: 'a done job',
      items: [choreItem({ id: 1, title: 'Wipe the door', isDone: true, creditId: 2 })],
      words: 'Jo did it',
    },
    { name: 'no jobs', items: [], words: 'Nothing up for grabs' },
  ])('says the right words for $name', async ({ items, words }) => {
    show({ api: withGrabs(items) });
    expect(await screen.findByText(words)).toBeVisible();
  });

  it.each<{ name: string; who: Who; personId?: number; page?: number; sent: object }>([
    { name: 'a parent signed in takes it for themselves', who: 'parent', sent: {} },
    { name: 'a kid takes it for themselves', who: 'kid', personId: 3, sent: {} },
    { name: "a parent on Wren's page names Wren", who: 'parent', page: 4, sent: { personId: 4 } },
    { name: 'a kid on their own page names no one', who: 'kid', personId: 3, page: 3, sent: {} },
  ])('$name', async ({ who, personId, page, sent }) => {
    const bodies: unknown[] = [];
    show({
      who,
      api: takes(bodies),
      ...(personId !== undefined && { personId }),
      ...(page !== undefined && { page }),
    });
    await userEvent.click(
      await screen.findByRole('checkbox', { name: /Return the library books/ }),
    );
    await waitFor(() => {
      expect(bodies).toEqual([sent]);
    });
  });

  it('asks who it is at a bare wall, then takes it', async () => {
    const bodies: unknown[] = [];
    let here = session({ kind: 'device', canAdmin: false });
    show({
      who: 'wall',
      api: {
        ...takes(bodies),
        'GET /session': () => here,
        'POST /session/face': () => {
          here = session({ kind: 'pin', personId: 3, role: 'kid' });
          return here;
        },
      },
    });
    await userEvent.click(
      await screen.findByRole('checkbox', { name: /Return the library books/ }),
    );
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    expect(bodies).toEqual([]);
    await userEvent.click(within(question).getByText('Fi'));
    await waitFor(() => {
      expect(bodies).toEqual([{}]);
    });
  });

  it("shows the server's sentence when a take is refused, and keeps the list", async () => {
    show({
      api: {
        ...choresStubs(),
        'PUT /chores/jobs/{id}/done': () => refuse(409, 'Someone already took that one.'),
      },
    });
    await userEvent.click(
      await screen.findByRole('checkbox', { name: /Return the library books/ }),
    );
    expect(await screen.findByText('Someone already took that one.')).toBeVisible();
    expect(screen.getByRole('checkbox', { name: /Return the library books/ })).not.toBeChecked();
  });

  it.each<{
    name: string;
    who: Who;
    personId?: number;
    creditId: number;
    refusal?: string;
  }>([
    { name: "a parent takes back Jo's grab", who: 'parent', creditId: 2 },
    { name: 'a kid takes back their own grab', who: 'kid', personId: 3, creditId: 3 },
    {
      name: "a kid cannot take back Jo's grab",
      who: 'kid',
      personId: 3,
      creditId: 2,
      refusal: 'You cannot see or change this.',
    },
  ])('$name', async ({ who, personId, creditId, refusal }) => {
    const asked: string[] = [];
    show({
      who,
      ...(personId !== undefined && { personId }),
      api: {
        ...withGrabs([choreItem({ id: 7, title: 'Wipe the door', isDone: true, creditId })]),
        'DELETE /chores/jobs/{id}/done': ({ path }) => {
          asked.push(String(path['id']));
          return refusal ? refuse(403, refusal) : choreTickResult();
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Wipe the door/ }));
    await waitFor(() => {
      expect(asked).toEqual(['7']);
    });
    const sentences = refusal ? [refusal] : [];
    for (const sentence of sentences) {
      expect(await screen.findByText(sentence)).toBeVisible();
    }
    // The state is the server's: a refused take back leaves the grab done.
    expect(screen.getByRole('checkbox', { name: /Wipe the door/ })).toBeChecked();
  });

  it('opens every grab full screen', async () => {
    show();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Open Up for grabs full screen' }),
    );
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByRole('checkbox', { name: /Return the library books/ })).toBeVisible();
  });
});

const many = Array.from({ length: 9 }, (_, index) =>
  choreItem({ id: 100 + index, title: `Grab ${String(index + 1)}`, stars: 1 }),
);

async function openSheet(shown: Shown) {
  show(shown);
  await userEvent.click(
    await screen.findByRole('button', { name: 'Open Up for grabs full screen' }),
  );
  return within(await screen.findByRole('dialog', { name: 'Up for grabs' }));
}

describe('Up for grabs, full screen', () => {
  it.each<{ who: Who | 'service'; personId?: number; canAdd: boolean }>([
    { who: 'parent', canAdd: true },
    { who: 'wall', canAdd: true },
    { who: 'kid', personId: 3, canAdd: false },
    { who: 'nobody', canAdd: false },
    { who: 'service', canAdd: false },
  ])('says its name once, for a $who, with the + $canAdd', async ({ who, personId, canAdd }) => {
    const sheet = await openSheet(
      who === 'service'
        ? {
            who: 'wall',
            api: {
              ...choresStubs(),
              'GET /session': () => session({ kind: 'service', canAdmin: true }),
            },
          }
        : { who, ...(personId !== undefined && { personId }) },
    );
    expect(await sheet.findByRole('checkbox', { name: /Return the library books/ })).toBeVisible();
    expect(sheet.getAllByText(/up for grabs/i)).toHaveLength(1);
    expect(sheet.queryByText('Anyone can do these')).toBeNull();
    expect(sheet.queryByText('Anyone')).toBeNull();
    expect(sheet.queryByRole('button', { name: 'Add a job anyone can do' }) !== null).toBe(canAdd);
  });

  it.each<{ name: string; grabs: ReturnType<typeof choreItem>[]; shows: string[] }>([
    { name: 'every row, however many', grabs: many, shows: many.map((grab) => grab.title) },
    {
      name: 'who did a done one',
      grabs: [choreItem({ id: 1, title: 'Wipe the door', isDone: true, creditId: 3 })],
      shows: ['Wipe the door', 'Fi did it'],
    },
    { name: 'that there is nothing', grabs: [], shows: ['Nothing up for grabs'] },
  ])('shows $name', async ({ grabs, shows }) => {
    const sheet = await openSheet({ api: withGrabs(grabs) });
    for (const words of shows) expect(await sheet.findByText(words)).toBeVisible();
    expect(sheet.queryByText(/more$/)).toBeNull();
  });

  it('ticks a grab from the sheet through the server', async () => {
    const bodies: unknown[] = [];
    const sheet = await openSheet({ api: takes(bodies) });
    await userEvent.click(await sheet.findByRole('checkbox', { name: /Return the library books/ }));
    await waitFor(() => {
      expect(bodies).toHaveLength(1);
    });
  });
});

describe('a done grab and who may take it back', () => {
  it.each<{ where: 'tile' | 'sheet'; canUntick: boolean }>([
    { where: 'tile', canUntick: true },
    { where: 'tile', canUntick: false },
    { where: 'sheet', canUntick: true },
    { where: 'sheet', canUntick: false },
  ])('on the $where with canUntick $canUntick', async ({ where, canUntick }) => {
    const asked: string[] = [];
    const api: Api = {
      ...withGrabs([
        { ...choreItem({ id: 7, title: 'Wipe the door', isDone: true, creditId: 2 }), canUntick },
      ]),
      'DELETE /chores/jobs/{id}/done': ({ path }) => {
        asked.push(String(path['id']));
        return choreTickResult();
      },
    };
    let scope: Pick<typeof screen, 'findByRole'> = screen;
    if (where === 'sheet') scope = await openSheet({ api });
    else show({ api });
    const row = await scope.findByRole('checkbox', { name: /Wipe the door/ });
    if (canUntick) expect(row).not.toHaveAttribute('aria-disabled');
    else expect(row).toHaveAttribute('aria-disabled', 'true');
    await userEvent.click(row);
    expect(asked).toEqual(canUntick ? ['7'] : []);
    // No reason is drawn on the screen: the server has several and says its own.
    expect(screen.queryByText(/only a parent|not allowed|cannot/i)).toBeNull();
  });
});
