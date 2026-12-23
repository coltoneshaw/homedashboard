import { useQueryClient } from '@tanstack/react-query';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { useBudgetProbe } from '@/test/useBudgetProbe';
import { session } from '@/test/wireFixtures';
import { ParentButton } from './ParentButton';
import { useSessionEnds } from './useSession';

/*
Stands for a tile that drew the budget, and a clock the test moves.
*/
function Probe() {
  const client = useQueryClient();
  useBudgetProbe();
  return (
    <button
      onClick={() => {
        client.setQueryData(qk.session.all(), session({ kind: 'device', canAdmin: false }));
      }}
    >
      The PIN runs out
    </button>
  );
}

/*
The rule each shell holds (in `HereHost`): whoever signed in leaves, what was
sent to them goes.
*/
function Ends() {
  useSessionEnds();
  return null;
}

/*
Fetches the budget once, as a tile that is then gone from the screen.
*/
function Seed() {
  useBudgetProbe();
  return null;
}

function Reader() {
  const budget = useBudgetProbe();
  return <p>{JSON.stringify(budget.data ?? 'nothing')}</p>;
}

function Later() {
  const [shown, show] = useState(false);
  return shown ? (
    <Reader />
  ) : (
    <button
      onClick={() => {
        show(true);
      }}
    >
      Open Money
    </button>
  );
}

describe('ParentButton', () => {
  it("takes only a parent's PIN, and says why another one will not do", async () => {
    const tried: string[] = [];
    let here = session({ kind: 'device', canAdmin: false });
    stubApi({
      'GET /session': () => here,
      'POST /session/pin': ({ body }) => {
        // The PIN is all that is sent, with a word that only a parent will do.
        expect(body).toEqual({ pin: expect.any(String) as string, parentOnly: true });
        tried.push('pin');
        if (tried.length === 1) return refuse(401, 'Wrong PIN. 4 tries left.');
        if (tried.length === 2) return refuse(403, "That is not a parent's PIN.");
        here = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
        return here;
      },
    });
    renderUi(<ParentButton />);
    await userEvent.click(await screen.findByRole('button', { name: "A parent's PIN" }));
    const gate = await screen.findByRole('dialog');
    // Nobody is asked who they are: the PIN says it.
    const tap = async (pin: string) => {
      for (const digit of pin) {
        await userEvent.click(within(gate).getByRole('button', { name: digit }));
      }
    };
    await tap('9999');
    expect(await within(gate).findByRole('alert')).toHaveTextContent('Wrong PIN. 4 tries left.');
    // A child's own PIN is a right one, and still does not let them in.
    await tap('2468');
    expect(await within(gate).findByRole('alert')).toHaveTextContent("That is not a parent's PIN.");
    await tap('1234');
    expect(
      await screen.findByRole('button', { name: 'A parent is signed in. Sign out' }),
    ).toBeVisible();
    expect(tried).toHaveLength(3);
  });

  it('is not there on a phone someone is signed in on as themselves', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'sso', canAdmin: true, personId: 1, role: 'parent' }),
    });
    renderUi(<p>Their own phone</p>);
    renderUi(<ParentButton />);
    expect(await screen.findByText('Their own phone')).toBeVisible();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it("fetches everything again when a parent's PIN runs out, so what was only theirs goes", async () => {
    let fetched = 0;
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
      'GET /money/budget': () => {
        fetched += 1;
        return {} as never;
      },
    });
    renderUi(
      <>
        <ParentButton />
        <Ends />
        <Probe />
      </>,
    );
    expect(
      await screen.findByRole('button', { name: 'A parent is signed in. Sign out' }),
    ).toBeVisible();
    await vi.waitFor(() => {
      expect(fetched).toBe(1);
    });
    await userEvent.click(screen.getByRole('button', { name: 'The PIN runs out' }));
    await vi.waitFor(() => {
      expect(fetched).toBe(2);
    });
  });

  it('never serves what a parent was sent once the PIN has run out, mounted or not, fetch failing or not', async () => {
    let isParent = true;
    let isFailing = false;
    stubApi({
      'DELETE /session/pin': () => undefined,
      'GET /session': () =>
        session(
          isParent
            ? { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }
            : { kind: 'device', canAdmin: false },
        ),
      'GET /money/budget': () => {
        if (!isParent && isFailing) return refuse(500, 'down');
        return (isParent ? { amounts: 1 } : { shares: 1 }) as never;
      },
    });
    renderUi(
      <>
        <ParentButton />
        <Seed />
        <Later />
      </>,
    );
    await screen.findByRole('button', { name: 'A parent is signed in. Sign out' });
    // The parent's answer is in the cache, and nothing is drawing it.
    await vi.waitFor(() => {
      expect(screen.getByRole('button', { name: 'Open Money' })).toBeVisible();
    });
    isParent = false;
    isFailing = true;
    await userEvent.click(screen.getByRole('button', { name: 'A parent is signed in. Sign out' }));
    await userEvent.click(screen.getByRole('button', { name: 'Open Money' }));
    // Never the parent's answer, even while the new fetch fails.
    await vi.waitFor(() => {
      expect(screen.getByText('"nothing"')).toBeVisible();
    });
    expect(screen.queryByText(/amounts/)).not.toBeInTheDocument();
  });
});
