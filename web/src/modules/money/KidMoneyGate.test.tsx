import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { resetBoards } from '@/shared/board';
import { refuse } from '@/test/stubApi';
import { renderModule } from '@/test/renderModule';
import { moneyKid, session } from '@/test/wireFixtures';
import { moneyModule } from './module';

async function tap(pin: string) {
  for (const digit of pin) await userEvent.click(screen.getByRole('button', { name: digit }));
}

describe('KidMoneyGate', () => {
  beforeEach(() => {
    resetBoards();
  });

  it("asks the wall for the kid's own PIN and sends no Money request before it is right", async () => {
    const board = vi.fn(() => refuse(404, 'none'));
    const kidMoney = vi.fn(() => moneyKid());
    let here = session({ kind: 'device', canAdmin: false });
    const body = vi.fn();
    const ended = vi.fn();
    const view = renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'GET /session': () => here,
        'DELETE /session/pin': () => {
          ended();
          here = session({ kind: 'device', canAdmin: false });
        },
        'GET /boards/{key}': board,
        'GET /money/kid': kidMoney,
        'POST /session/pin': (request) => {
          body(request.body);
          here = session({
            kind: 'pin',
            canAdmin: false,
            personId: 3,
            role: 'kid',
          });
          return here;
        },
      },
    });
    expect(await screen.findByText(/, tap your PIN to open your money/)).toBeVisible();
    expect(board).not.toHaveBeenCalled();
    expect(kidMoney).not.toHaveBeenCalled();
    // The page's frame is behind the ask, with none of the kid's tiles in it.
    expect(screen.getByRole('heading', { name: "Fi's money" })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to everyone' })).toBeInTheDocument();
    expect(screen.queryByText('A little behind')).toBeNull();
    await tap('1234');
    // The right PIN makes the session the kid's; the page shows their tiles
    // and the gate stays mounted, so leaving can still end the PIN.
    expect(await screen.findByRole('heading', { name: "Fi's money" })).toBeVisible();
    expect(await screen.findByText('A little behind')).toBeVisible();
    expect(body).toHaveBeenCalledWith({ pin: '1234', personId: 3 });
    expect(kidMoney).toHaveBeenCalled();
    // Leaving the page ends the kid's PIN, so their money is shut again.
    view.unmount();
    await vi.waitFor(() => {
      expect(ended).toHaveBeenCalledTimes(1);
    });
  });

  it('shows the wrong-PIN state and keeps the page shut', async () => {
    const board = vi.fn(() => refuse(404, 'none'));
    renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'GET /boards/{key}': board,
        'POST /session/pin': () => refuse(401, 'Wrong PIN. 4 tries left.'),
      },
    });
    await screen.findByText(/tap your PIN/);
    await tap('0000');
    expect(await screen.findByText('Wrong PIN. 4 tries left.')).toBeVisible();
    expect(board).not.toHaveBeenCalled();
  });

  it('says a parent can set the PIN when the kid has none', async () => {
    renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'POST /session/pin': () => refuse(409, 'That person has no PIN yet.'),
      },
    });
    await screen.findByText(/tap your PIN/);
    await tap('1111');
    expect(
      await screen.findByText(/has no PIN yet. Ask a parent to set one in Admin./),
    ).toBeVisible();
  });

  it('does not ask a kid signed in as themselves on their phone', async () => {
    renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'GET /session': () => session({ kind: 'sso', canAdmin: false, personId: 3, role: 'kid' }),
        'GET /boards/{key}': () => refuse(404, 'none'),
        'GET /money/kid': () => moneyKid(),
      },
    });
    expect(await screen.findByRole('heading', { name: /money/i })).toBeVisible();
    expect(screen.queryByText(/tap your PIN/)).toBeNull();
  });
});
