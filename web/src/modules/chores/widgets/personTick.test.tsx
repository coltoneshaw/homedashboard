import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link, useParams } from 'react-router';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderUi';
import { choreTickResult, session } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { choresModule } from '../module';

// The seed family is Alex 1, Jo 2, Fi 3 and Wren 4. A grab is on the board of
// whoever's page it is, and "My jobs" is the tile that takes it.
function Harness() {
  const page = Number(useParams()['id']);
  return (
    <>
      <Link to="/host/2">Jo</Link>
      <Link to="/host/4">Wren</Link>
      <BoardPage
        board="tilehost"
        title="Host"
        personId={page}
        defaults={[{ id: 'chores.mine', widget: 'chores.mine', size: '2x2' }]}
      />
    </>
  );
}

const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host/:id', Component: Harness }],
});

function serve(options: {
  who: 'parent' | 'kid' | 'wall';
  at: number;
  personId?: number;
  more?: Parameters<typeof renderModule>[1]['api'];
}) {
  const { who, at, personId, more = {} } = options;
  const bodies: unknown[] = [];
  renderModule(host, {
    at: `/host/${String(at)}`,
    beside: [choresModule],
    who,
    ...(personId !== undefined && { personId }),
    api: {
      ...choresStubs(),
      ...more,
      'PUT /chores/jobs/{id}/done': ({ body }) => {
        bodies.push(body);
        return choreTickResult();
      },
    },
  });
  return bodies;
}

const take = async () => {
  await userEvent.click(await screen.findByRole('button', { name: "I'll do it" }));
};

describe('who gets a grab taken on a person page', () => {
  it.each([
    {
      name: "a parent on someone else's page names that person",
      who: 'parent' as const,
      personId: 1,
      at: 2,
      sent: { personId: 2 },
    },
    {
      name: 'a parent on their own page names themselves',
      who: 'parent' as const,
      personId: 2,
      at: 2,
      sent: { personId: 2 },
    },
    {
      name: 'a kid on their own page names no one',
      who: 'kid' as const,
      personId: 3,
      at: 3,
      sent: {},
    },
  ])('$name', async ({ who, personId, at, sent }) => {
    const bodies = serve({ who, personId, at });
    await take();
    await waitFor(() => {
      expect(bodies).toEqual([sent]);
    });
  });

  it('names no one when a kid is picked at the bare wall', async () => {
    let here = session({ kind: 'device', canAdmin: false });
    const bodies = serve({
      who: 'wall',
      at: 3,
      more: {
        'GET /session': () => here,
        'POST /session/face': () => {
          here = session({ kind: 'pin', personId: 3, role: 'kid' });
          return here;
        },
      },
    });
    await take();
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    expect(bodies).toEqual([]);
    await userEvent.click(within(question).getByText('Fi'));
    await waitFor(() => {
      expect(bodies).toEqual([{}]);
    });
  });

  it("names the page's person when a parent gives their PIN at the bare wall", async () => {
    let here = session({ kind: 'device', canAdmin: false });
    const bodies = serve({
      who: 'wall',
      at: 4,
      more: {
        'GET /session': () => here,
        'POST /session/pin': () => {
          here = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
          return here;
        },
      },
    });
    await take();
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.click(within(question).getByText('Alex'));
    const pad = await screen.findByRole('dialog', { name: "Alex's PIN" });
    for (const digit of '1234') {
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    }
    await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(bodies).toEqual([{ personId: 4 }]);
    });
  });

  it("follows the page: from Jo's page to Wren's, the grab names Wren", async () => {
    const bodies = serve({ who: 'parent', personId: 1, at: 2 });
    await screen.findByRole('button', { name: "I'll do it" });
    await userEvent.click(screen.getByRole('link', { name: 'Wren' }));
    await take();
    await waitFor(() => {
      expect(bodies).toEqual([{ personId: 4 }]);
    });
  });
});
