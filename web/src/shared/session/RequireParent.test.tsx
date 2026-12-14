import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { RequireParent } from './RequireParent';

describe('RequireParent', () => {
  it('shows what is inside to a parent with a PIN session', () => {
    stubApi();
    renderUi(
      <RequireParent>
        <p>People</p>
      </RequireParent>,
      { theme: 'admin', session: { kind: 'pin', personId: 1, role: 'parent', canAdmin: true } },
    );
    expect(screen.getByText('People')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('lets an SSO parent straight through', () => {
    stubApi();
    renderUi(
      <RequireParent>
        <p>People</p>
      </RequireParent>,
      { theme: 'admin', session: { kind: 'sso', personId: 2, role: 'parent', canAdmin: true } },
    );
    expect(screen.getByText('People')).toBeInTheDocument();
  });

  it('hides it on a bare device and opens the PIN pad', async () => {
    stubApi();
    renderUi(
      <RequireParent>
        <p>People</p>
      </RequireParent>,
      { theme: 'admin' },
    );
    expect(screen.queryByText('People')).not.toBeInTheDocument();
    expect(screen.getByText("Admin opens with a parent's PIN.")).toBeInTheDocument();
    const dialog = await screen.findByRole('dialog', { name: 'Parents only' });
    expect(await within(dialog).findByText('Who is unlocking?')).toBeInTheDocument();
  });

  it('keeps a kid out, offers the pad again and the way back', async () => {
    stubApi();
    renderUi(
      <RequireParent>
        <p>People</p>
      </RequireParent>,
      { theme: 'admin', session: { kind: 'pin', personId: 3, role: 'kid', canAdmin: false } },
    );
    expect(screen.queryByText('People')).not.toBeInTheDocument();
    const dialog = await screen.findByRole('dialog', { name: 'Parents only' });
    await userEvent.click(await within(dialog).findByRole('button', { name: 'Colton' }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Not now' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();

    expect(screen.getByRole('link', { name: 'Back to the wall' })).toHaveAttribute('href', '/');
    await userEvent.click(screen.getByRole('button', { name: 'Enter a PIN' }));
    expect(await screen.findByRole('dialog', { name: 'Parents only' })).toBeInTheDocument();
  });
});
