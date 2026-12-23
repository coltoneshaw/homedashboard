import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { BoardPage, defineModule } from '@/shared/board';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderUi';
import { redemption, redemptionResult, rewardShop } from '@/test/wireFixtures';
import { choresModule } from '../module';

// The seed family: Alex (1) and Jo (2) are parents, Fi (3) and Wren (4) kids.
// The shop sits on a person's page, so a face tapped in the dock (which opens
// that person's page) keeps it in view.
function PersonBoard() {
  return (
    <BoardPage
      board="rewards.host"
      title="A person's page"
      defaults={[{ id: 'chores.rewards', widget: 'chores.rewards', size: '2x1' }]}
    />
  );
}

const host = defineModule({
  id: 'rewardshost',
  name: 'Rewards host',
  routes: [{ path: '/me/:personId', Component: PersonBoard }],
});

const { shop } = choresHousehold();

interface Sent {
  buys: unknown[];
  spins: unknown[];
}

function render(row: { who: 'parent' | 'kid'; personId: number; at: string }): Sent {
  const sent: Sent = { buys: [], spins: [] };
  renderModule(host, {
    at: row.at,
    beside: [choresModule],
    who: row.who,
    personId: row.personId,
    api: {
      ...choresStubs(),
      'GET /rewards': () => rewardShop({ ...shop, starsToSpin: 0, balance: 20 }),
      'POST /rewards/{id}/buy': ({ body }) => {
        sent.buys.push(body);
        return redemptionResult();
      },
      'POST /rewards/spin': ({ body }) => {
        sent.spins.push(body);
        return redemptionResult({ redemption: redemption({ id: 5, kind: 'spin', rewardId: 2 }) });
      },
    },
  });
  return sent;
}

// Who is signed in, whose page, and whether a parent first taps a kid's face to act for them.
const rows = [
  {
    who: 'parent' as const,
    personId: 1,
    at: '/me/1',
    act: undefined,
    note: 'a parent for themselves names nobody',
    forWhom: 'For Alex.',
    body: {},
  },
  {
    who: 'parent' as const,
    personId: 1,
    at: '/me/1',
    act: 'Fi',
    note: 'a parent acting for Fi names Fi',
    forWhom: 'For Fi.',
    body: { personId: 3 },
  },
  {
    who: 'kid' as const,
    personId: 3,
    at: '/me/4',
    act: undefined,
    note: "Fi on Wren's page names nobody: a kid is themselves",
    forWhom: 'For Fi.',
    body: {},
  },
];

async function actFirst(act: string | undefined) {
  if (act === undefined) return;
  const dock = within(screen.getByRole('navigation', { name: 'Screens' }));
  await userEvent.click(await dock.findByRole('button', { name: act }));
  expect(await dock.findByRole('button', { name: `Signed in: Alex for ${act}` })).toBeVisible();
}

describe('a reward chosen by whoever is here', () => {
  it.each(rows)('buy: $note', async ({ who, personId, at, act, forWhom, body }) => {
    const sent = render({ who, personId, at });
    await screen.findByRole('button', { name: 'Get it: Pick the film' });
    await actFirst(act);
    await userEvent.click(await screen.findByRole('button', { name: 'Get it: Pick the film' }));
    const ask = await screen.findByRole('dialog', { name: 'Spend 10 stars on Pick the film?' });
    expect(within(ask).getByText(forWhom)).toBeVisible();
    await userEvent.click(within(ask).getByRole('button', { name: 'Get it' }));
    await waitFor(() => {
      expect(sent.buys).toEqual([body]);
    });
  });

  it.each(rows)('spin: $note', async ({ who, personId, at, act, forWhom, body }) => {
    const sent = render({ who, personId, at });
    await screen.findByRole('button', { name: 'Get it: Spin the wheel' });
    await actFirst(act);
    await userEvent.click(await screen.findByRole('button', { name: 'Get it: Spin the wheel' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Spin the wheel' }));
    const ask = await screen.findByRole('dialog', { name: 'Spend 20 stars on a spin?' });
    expect(within(ask).getByText(forWhom)).toBeVisible();
    await userEvent.click(within(ask).getByRole('button', { name: 'Spin' }));
    await waitFor(() => {
      expect(sent.spins).toEqual([body]);
    });
  });
});
