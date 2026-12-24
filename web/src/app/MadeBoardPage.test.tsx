import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';
import type { MadeBoard } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { board, session } from '@/test/wireFixtures';
import { MadeBoardPage } from './MadeBoardPage';

const parentSession = session({ kind: 'pin', personId: 1, canAdmin: true });
const kidSession = session({ kind: 'pin', personId: 3, canAdmin: false });

const made = (name: string): MadeBoard => ({
  key: 'garage',
  name,
  madeAt: '2026-12-20T10:00:00Z',
});

function open(at: string) {
  return renderUi(
    <Routes>
      <Route path="/boards/:key" element={<MadeBoardPage />} />
      <Route path="/today" element={<p>Today</p>} />
    </Routes>,
    { route: at },
  );
}

describe('a board a parent made', () => {
  it.each([
    ['a key the server did not send', '/boards/secret'],
    ['a key nothing answers', '/boards/nothing'],
  ])('is Page not found for %s', async (_name, at) => {
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [made('Garage')] }),
      'GET /modules': () => ({ modules: [] }),
    });
    open(at);
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeInTheDocument();
  });

  it('gives a parent Rename and Remove, and a child neither', async () => {
    const answers = (who: typeof parentSession) => ({
      'GET /session': () => who,
      'GET /made-boards': () => ({ boards: [made('Garage')] }),
      'GET /boards/{key}': () => board({ key: 'garage' }),
      'GET /modules': () => ({ modules: [] }),
    });
    stubApi(answers(kidSession));
    const kid = open('/boards/garage');
    expect(await screen.findByRole('heading', { name: 'Garage' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Board' })).not.toBeInTheDocument();
    kid.unmount();

    stubApi(answers(parentSession));
    open('/boards/garage');
    expect(await screen.findByRole('button', { name: 'Board' })).toBeInTheDocument();
  });

  it('renames, and removes only after asking', async () => {
    const user = userEvent.setup();
    const seen: string[] = [];
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [made('Garage')] }),
      'GET /boards/{key}': () => board({ key: 'garage' }),
      'GET /modules': () => ({ modules: [] }),
      'PUT /made-boards/{key}': ({ body }) => {
        seen.push(`rename ${body.name}`);
        return made(body.name);
      },
      'DELETE /made-boards/{key}': () => {
        seen.push('remove');
        return new Response(null, { status: 204 });
      },
    });
    open('/boards/garage');
    await user.click(await screen.findByRole('button', { name: 'Board' }));
    const name = screen.getByRole('textbox', { name: /Name/ });
    await user.clear(name);
    await user.type(name, 'Workshop');
    await user.click(screen.getByRole('button', { name: 'Rename' }));
    await waitFor(() => {
      expect(seen).toEqual(['rename Workshop']);
    });

    await user.click(await screen.findByRole('button', { name: 'Board' }));
    await user.click(screen.getByRole('button', { name: 'Remove' }));
    const ask = await screen.findByRole('dialog', { name: /Remove/ });
    expect(within(ask).getByText(/cannot be undone/)).toBeInTheDocument();
    expect(seen).toEqual(['rename Workshop']);
    await user.click(within(ask).getByRole('button', { name: 'Remove the board' }));
    expect(await screen.findByText('Today')).toBeInTheDocument();
    expect(seen).toEqual(['rename Workshop', 'remove']);
  });
});
