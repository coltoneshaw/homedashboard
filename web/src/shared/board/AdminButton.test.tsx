import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { HeaderRow } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { AdminButton } from './AdminButton';
import { useSession } from './useSession';

/*
The header once the session has answered: jsdom has no resize events, so
the row is measured with the button already in it.
*/
function Header() {
  const session = useSession();
  return session.data ? <HeaderRow lead="Today" room={12} tools={<AdminButton />} /> : null;
}

describe('AdminButton', () => {
  it.each([
    ['a parent', session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }), true],
    ['a parent on their phone', session({ kind: 'sso', canAdmin: true, personId: 1 }), true],
    ['a kid', session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid' }), false],
    ['nobody signed in', session({ kind: 'device', canAdmin: false }), false],
  ])('%s: shown is %s', async (_who, here, isShown) => {
    stubApi({ 'GET /session': () => here });
    renderUi(<AdminButton />);
    if (isShown) {
      expect(await screen.findByRole('link', { name: 'Admin' })).toHaveAttribute('href', '/admin');
    } else {
      // Wait for the session to answer before saying it is not there.
      await vi.waitFor(() => {
        expect(screen.queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();
      });
    }
  });

  it('is inside More where the header folds, and keyboard reachable there', async () => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(200);
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(120);
    stubApi({
      'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
    });
    renderUi(<Header />);
    const more = await screen.findByRole('button', { name: 'More' });
    expect(screen.queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();
    more.focus();
    await userEvent.keyboard('{Enter}');
    await userEvent.tab();
    expect(await screen.findByRole('link', { name: 'Admin' })).toHaveFocus();
    vi.restoreAllMocks();
  });
});
