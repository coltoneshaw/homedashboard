import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { BoardPage, defineModule } from '@/shared/board';
import type { Redemption } from '@/lib/wire';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { refuse, renderAdmin, renderModule, renderUi, stubApi } from '@/test/renderUi';
import { personList, redemption, redemptionList, rewardShop, starBank } from '@/test/wireFixtures';
import { choresModule } from './module';
import { StarBankTile } from './widgets/StarBankTile';
import { byWords } from './widgets/shop';

// The seed family: Alex (1) and Jo (2) are parents, Fi (3) and Wren (4) kids.
const family = [
  { id: 1, name: 'Alex' },
  { id: 2, name: 'Jo' },
  { id: 3, name: 'Fi' },
];

// Who a choice is for and who made it, as the server sends it, and the words each list says.
const choices = [
  {
    what: 'a kid chose for herself',
    last: { personId: 3, doneById: 3 },
    by: ', by Fi',
    admin: { who: 'Fi', by: null },
  },
  {
    what: 'a parent chose for a kid',
    last: { personId: 3, doneById: 1 },
    by: ', for Fi, by Alex',
    admin: { who: 'Fi', by: 'by Alex' },
  },
  {
    what: 'a parent chose for themselves',
    last: { personId: 2, doneById: 2 },
    by: ', by Jo',
    admin: { who: 'Jo', by: null },
  },
] as const;

const { shop } = choresHousehold();

function film(last: Partial<Redemption>) {
  return redemption({ id: 9, kind: 'buy', title: 'Pick the film', cost: 10, ...last });
}

function Harness() {
  return (
    <BoardPage
      board="tilehost"
      title="Host"
      defaults={[{ id: 'chores.rewards', widget: 'chores.rewards', size: '2x1' }]}
    />
  );
}

const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host', Component: Harness }],
});

describe('who a choice was for, and who made it', () => {
  it.each([
    ...choices.map(({ what, last, by }) => ({ what, last, by })),
    { what: 'nobody the family knows', last: { personId: 99 }, by: '' },
    { what: 'nobody named', last: {}, by: '' },
    { what: 'a choice from before who made it was kept', last: { personId: 3 }, by: ', by Fi' },
  ])('$what', ({ last, by }) => {
    expect(byWords(last, family)).toBe(by);
  });

  it.each(choices)('the last bought line: $what', async ({ last, by }) => {
    renderModule(host, {
      at: '/host',
      beside: [choresModule],
      who: 'wall',
      api: {
        ...choresStubs(),
        // A short tile shows the last choice while it can still be taken back.
        'GET /rewards': () =>
          rewardShop({
            ...shop,
            lastRedemption: film({ ...last, canUndo: true, undoUntil: null }),
          }),
      },
    });
    expect(await screen.findByText(`Pick the film${by}`)).toBeVisible();
  });

  it.each(choices)('the star bank, what was spent last: $what', async ({ last, by }) => {
    stubApi({
      'GET /session': () => refuse(401, 'none'),
      'GET /people': () => personList(),
      ...choresStubs(),
      'GET /stars': () => starBank({ balance: 41, addedThisWeek: 29, spentThisWeek: 12 }),
      'GET /rewards': () => rewardShop({ ...shop, lastRedemption: film(last) }),
    });
    renderUi(<StarBankTile settings={{}} size="2x1" />);
    expect(await screen.findByText(`Pick the film, 10 ★${by}`)).toBeVisible();
  });

  it.each(choices)("Admin's list of choices: $what", async ({ last, admin }) => {
    renderAdmin(choresModule, 'rewards', {
      api: {
        ...choresStubs(),
        'GET /rewards/redemptions': () =>
          redemptionList({
            redemptions: [redemption({ id: 7, title: 'Pick the movie', ...last })],
          }),
      },
    });
    const row = await screen.findByRole('row', { name: /Pick the movie/ });
    expect(row).toHaveTextContent(admin.who);
    if (admin.by === null) expect(row).not.toHaveTextContent(/by /);
    else expect(row).toHaveTextContent(admin.by);
  });
});
