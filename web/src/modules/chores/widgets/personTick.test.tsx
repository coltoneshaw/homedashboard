import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderUi';
import { choreTickResult, choresBoard, chorePerson, session } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { choresModule } from '../module';

// Jo is 2 in the chores household, and the page under test is Jo's.
const PAGE = 2;

function Harness() {
  return (
    <BoardPage
      board="tilehost"
      title="Host"
      personId={PAGE}
      defaults={[
        {
          id: 'chores.person:2',
          widget: 'chores.person',
          size: '2x1',
          settings: { personId: PAGE },
        },
      ]}
    />
  );
}

const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host', Component: Harness }],
});

const board = () => {
  const { items } = choresHousehold();
  const done = { ...items.bins, isDone: true, tickId: 5 };
  return choresBoard({
    people: [chorePerson({ personId: PAGE, jobs: [items.feed, done], leftThisWeek: 1 })],
  });
};

function serve(options: {
  who: 'parent' | 'kid' | 'wall';
  personId?: number;
  more?: Parameters<typeof renderModule>[1]['api'];
}) {
  const { who, personId, more = {} } = options;
  const bodies: unknown[] = [];
  const untick: string[] = [];
  renderModule(host, {
    at: '/host',
    beside: [choresModule],
    who,
    ...(personId !== undefined && { personId }),
    api: {
      ...choresStubs(),
      ...more,
      'GET /chores': board,
      'PUT /chores/jobs/{id}/done': ({ body }) => {
        bodies.push(body);
        return choreTickResult();
      },
      'DELETE /chores/jobs/{id}/done': ({ path }) => {
        untick.push(String(path['id']));
        return choreTickResult();
      },
    },
  });
  return { bodies, untick };
}

describe('who gets a job ticked on a person page', () => {
  it.each([
    {
      name: "a parent on someone else's page names that person",
      who: 'parent' as const,
      personId: 1,
      sent: { personId: PAGE },
    },
    { name: 'a kid names no one', who: 'kid' as const, personId: 3, sent: {} },
  ])('$name', async ({ who, personId, sent }) => {
    const { bodies } = serve({ who, personId });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the cat/ }));
    await waitFor(() => {
      expect(bodies).toEqual([sent]);
    });
  });

  it('names no one on an untick', async () => {
    const { bodies, untick } = serve({ who: 'parent', personId: 1 });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Take out the bins/ }));
    await waitFor(() => {
      expect(untick).toEqual(['11']);
    });
    expect(bodies).toEqual([]);
  });

  it('asks who it is at the bare wall before anything is sent', async () => {
    const { bodies } = serve({ who: 'wall' });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the cat/ }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    expect(within(question).getByText('Fi')).toBeVisible();
    expect(bodies).toEqual([]);
  });

  it("names the page's person when a parent gives their PIN at the bare wall", async () => {
    let here = session({ kind: 'device', canAdmin: false });
    const { bodies } = serve({
      who: 'wall',
      more: {
        'GET /session': () => here,
        'POST /session/pin': () => {
          here = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
          return here;
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the cat/ }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.click(within(question).getByText('Alex'));
    const pad = await screen.findByRole('dialog', { name: "Alex's PIN" });
    for (const digit of '1234') {
      await userEvent.click(within(pad).getByRole('button', { name: digit }));
    }
    await waitFor(() => {
      expect(bodies).toEqual([{ personId: PAGE }]);
    });
  });
});
