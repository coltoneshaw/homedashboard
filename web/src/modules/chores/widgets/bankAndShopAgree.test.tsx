import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { BoardPage, defineModule } from '@/shared/board';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderUi';
import { redemptionResult, rewardShop, starBank } from '@/test/wireFixtures';
import { choresModule } from '../module';

function Harness() {
  return (
    <BoardPage
      board="tilehost"
      title="Host"
      defaults={[
        { id: 'chores.rewards', widget: 'chores.rewards', size: '2x1' },
        { id: 'chores.bank', widget: 'chores.bank', size: '2x1' },
      ]}
    />
  );
}

const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host', Component: Harness }],
});

describe('the bank and the shop on one board', () => {
  it('say the same balance before a buy and after it', async () => {
    const { shop } = choresHousehold();
    let balance = 12;
    renderModule(host, {
      at: '/host',
      beside: [choresModule],
      who: 'parent',
      api: {
        ...choresStubs(),
        'GET /rewards': () => rewardShop({ ...shop, balance }),
        'GET /stars': () => starBank({ balance }),
        'POST /rewards/{id}/buy': () => {
          balance = 2;
          return redemptionResult();
        },
      },
    });
    expect(await screen.findByText('12 ★ to spend')).toBeVisible();
    expect(await screen.findByText('12')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Get it: Pick the film' }));
    const ask = await screen.findByRole('dialog', { name: /Spend/ });
    await userEvent.click(within(ask).getByRole('button', { name: 'Get it' }));
    expect(await screen.findByText('2 ★ to spend')).toBeVisible();
    expect(await screen.findByText('2')).toBeVisible();
    expect(screen.queryByText('12')).toBeNull();
  });
});
