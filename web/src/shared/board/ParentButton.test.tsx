import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { ParentButton } from './ParentButton';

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
});
