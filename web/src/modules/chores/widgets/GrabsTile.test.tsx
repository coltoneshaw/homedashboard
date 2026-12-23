import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { choreItem, choreTickResult, session } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { choresModule } from '../module';

type Who = 'parent' | 'kid' | 'wall';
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
    expect(screen.getByRole('checkbox', { name: /Return the library books/ })).toBeVisible();
  });

  it('takes a done grab back', async () => {
    const asked: string[] = [];
    show({
      api: {
        ...withGrabs([choreItem({ id: 7, title: 'Wipe the door', isDone: true, creditId: 2 })]),
        'DELETE /chores/jobs/{id}/done': ({ path }) => {
          asked.push(String(path['id']));
          return choreTickResult();
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Wipe the door/ }));
    await waitFor(() => {
      expect(asked).toEqual(['7']);
    });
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
