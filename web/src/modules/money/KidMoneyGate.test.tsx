import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { refuse } from '@/test/stubApi';
import { renderModule } from '@/test/renderModule';
import type { Session } from '@/lib/wire';
import { qk } from '@/lib/queryKeys';
import { board, moneyKid, session } from '@/test/wireFixtures';
import { moneyModule } from './module';

async function tap(pin: string) {
  for (const digit of pin) await userEvent.click(screen.getByRole('button', { name: digit }));
  await userEvent.click(screen.getByRole('button', { name: 'OK' }));
}

describe('KidMoneyGate', () => {
  it("asks the wall for the kid's own PIN and sends no Money request before it is right", async () => {
    const boardRead = vi.fn(() => board());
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
        'GET /boards/{key}': boardRead,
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
    expect(await screen.findByText(/Tap your PIN to open your money/)).toBeVisible();
    expect(boardRead).not.toHaveBeenCalled();
    expect(kidMoney).not.toHaveBeenCalled();
    // The page's frame is behind the ask, with none of the kid's tiles in it.
    expect(screen.getByRole('heading', { name: "Fi's money" })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Today' })).toBeInTheDocument();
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
    const boardRead = vi.fn(() => board());
    renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'GET /boards/{key}': boardRead,
        'POST /session/pin': () => refuse(401, 'Wrong PIN. 4 tries left.'),
      },
    });
    await screen.findByText(/Tap your PIN/);
    await tap('0000');
    expect(await screen.findByText('Wrong PIN. 4 tries left.')).toBeVisible();
    expect(boardRead).not.toHaveBeenCalled();
  });

  it('says a parent can set the PIN when the kid has none', async () => {
    renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'POST /session/pin': () => refuse(409, 'That person has no PIN yet.'),
      },
    });
    await screen.findByText(/Tap your PIN/);
    await tap('1111');
    expect(
      await screen.findByText(/has no PIN yet. Ask a parent to set one in Admin./),
    ).toBeVisible();
  });

  // Everyone signed in as a person goes straight to the tiles, which name Fi;
  // the server answers each as it does (internal/money/kid.go).
  it.each([
    {
      reader: 'a parent by PIN at the wall',
      who: { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' },
      isShown: true,
    },
    {
      reader: 'a parent by the household sign-in',
      who: { kind: 'sso', canAdmin: true, personId: 2, role: 'parent' },
      isShown: true,
    },
    {
      reader: 'Fi herself, on her phone',
      who: { kind: 'sso', canAdmin: false, personId: 3, role: 'kid' },
      isShown: true,
    },
    {
      reader: 'Wren, another kid',
      who: { kind: 'pin', canAdmin: false, personId: 4, role: 'kid' },
      isShown: false,
    },
  ] as const)("$reader is not asked for Fi's PIN", async ({ who, isShown }) => {
    const asked: (string | null)[] = [];
    renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'GET /session': () => session(who),
        'GET /boards/{key}': () => board(),
        'GET /money/kid': ({ query }) => {
          const named = query.get('personId');
          asked.push(named);
          if (named !== null && who.role === 'kid' && named !== String(who.personId))
            return refuse(403, 'You cannot see or change this.');
          if (named === null && who.role === 'parent') return refuse(422, 'Which kid?');
          return moneyKid();
        },
      },
    });
    expect(await screen.findByRole('heading', { name: "Fi's money" })).toBeVisible();
    await waitFor(() => {
      expect(asked.length).toBeGreaterThan(0);
    });
    expect(screen.queryByText(/Tap your PIN/)).toBeNull();
    expect(new Set(asked)).toEqual(new Set(['3']));
    if (isShown) {
      expect(await screen.findByText('A little behind')).toBeVisible();
    } else {
      // One line for the page, not a notice in every tile.
      expect(await screen.findByText("Fi's money is not shown here.")).toBeVisible();
      expect(screen.queryByText('Not shown here')).toBeNull();
      expect(screen.queryByText('A little behind')).toBeNull();
      expect(screen.queryByText('This did not load')).toBeNull();
      expect(screen.getByRole('link', { name: 'Today' })).toBeVisible();
    }
  });

  // The reader changes on Fi's page: what the last one was sent is never drawn for the next.
  const sessions = {
    parent: { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' },
    fi: { kind: 'pin', canAdmin: false, personId: 3, role: 'kid' },
    wren: { kind: 'pin', canAdmin: false, personId: 4, role: 'kid' },
    wall: { kind: 'device', canAdmin: false },
  } as const;
  it.each([
    { change: 'a parent idles out to the bare wall', from: 'parent', to: 'wall' },
    { change: 'Fi, then Wren signs in over her', from: 'fi', to: 'wren' },
    { change: 'a parent, then Wren signs in over them', from: 'parent', to: 'wren' },
  ] as const)('$change', async ({ from, to }) => {
    let here: Partial<Session> = sessions[from];
    const view = renderModule(moneyModule, {
      at: '/money?kid=3',
      who: 'wall',
      api: {
        'GET /session': () => session(here),
        'DELETE /session/pin': () => {
          here = sessions.wall;
        },
        'GET /boards/{key}': () => board(),
        'GET /money/kid': ({ query }) => {
          if (here.personId === undefined) return refuse(403, 'You cannot see or change this.');
          const named = query.get('personId');
          return named !== null && here.role === 'kid' && named !== String(here.personId)
            ? refuse(403, 'You cannot see or change this.')
            : moneyKid();
        },
      },
    });
    expect(await screen.findByText('A little behind')).toBeVisible();
    // The session changes as signing in or the PIN running out sets it.
    here = sessions[to];
    // Watched from the change on, so a figure of Fi's drawn for one paint is caught.
    let isFiDrawn = false;
    const watch = new MutationObserver(() => {
      if (screen.queryByText('A little behind')) isFiDrawn = true;
    });
    watch.observe(document.body, { childList: true, subtree: true, characterData: true });
    await act(async () => {
      view.client.setQueryData(qk.session.all(), session(here));
      // TanStack Query tells the screen on the next tick; this lets it draw the new reader.
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    // Drawn for the new reader: should a figure stay drawn unchanged until the refetch, it shows here.
    expect(screen.queryByText('A little behind')).toBeNull();
    if (to === 'wall') {
      expect(await screen.findByText(/Tap your PIN to open your money/)).toBeVisible();
    } else {
      expect(await screen.findByText("Fi's money is not shown here.")).toBeVisible();
    }
    watch.disconnect();
    expect(isFiDrawn).toBe(false);
    expect(screen.queryByText('A little behind')).toBeNull();
  });
});
