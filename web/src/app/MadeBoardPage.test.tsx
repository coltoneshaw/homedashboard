import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Navigate, Route, Routes, useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import type { MadeBoard } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { board, madeBoard, moduleList, session } from '@/test/wireFixtures';
import { MadeBoardPage } from './MadeBoardPage';

const parentSession = session({ kind: 'pin', personId: 1, canAdmin: true });
const kidSession = session({ kind: 'pin', personId: 3, canAdmin: false });

const made = (name: string): MadeBoard =>
  madeBoard({
    key: 'garage',
    name,
    madeAt: '2026-12-20T10:00:00Z',
  });

function open(at: string) {
  return renderUi(
    <Routes>
      <Route path="/boards/:key" element={<MadeBoardPage />} />
      <Route path="/today" element={<p>Gone to the start</p>} />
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
      'GET /modules': () => moduleList(),
    });
    open(at);
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeInTheDocument();
  });

  it('gives a parent Rename and Remove, and a child neither', async () => {
    const answers = (who: typeof parentSession) => ({
      'GET /session': () => who,
      'GET /made-boards': () => ({ boards: [made('Garage')] }),
      'GET /boards/{key}': () => board({ key: 'garage' }),
      'GET /modules': () => moduleList(),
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
      'GET /modules': () => moduleList(),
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
    // The Board dialog is headed with the whole name, and says the limit before it stops anyone.
    expect(screen.getByRole('dialog', { name: 'Garage' })).toBeInTheDocument();
    expect(screen.getByText('40 characters at most')).toBeInTheDocument();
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
    expect(await screen.findByText('Gone to the start')).toBeInTheDocument();
    expect(seen).toEqual(['rename Workshop', 'remove']);
  });

  it('shows the sentence a refused Rename or Remove comes back with, and stays', async () => {
    const user = userEvent.setup();
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [made('Garage')] }),
      'GET /boards/{key}': () => board({ key: 'garage' }),
      'GET /modules': () => moduleList(),
      'PUT /made-boards/{key}': () => refuse(403, 'Only a parent renames a board'),
      'DELETE /made-boards/{key}': () => refuse(403, 'Only a parent removes a board'),
    });
    open('/boards/garage');
    await user.click(await screen.findByRole('button', { name: 'Board' }));
    await user.click(screen.getByRole('button', { name: 'Rename' }));
    expect(await screen.findByText('Only a parent renames a board')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Remove' }));
    const ask = await screen.findByRole('dialog', { name: /Remove/ });
    await user.click(within(ask).getByRole('button', { name: 'Remove the board' }));
    expect(await within(ask).findByText('Only a parent removes a board')).toBeInTheDocument();
    expect(screen.queryByText('Gone to the start')).not.toBeInTheDocument();
  });

  it('keeps the draft and shows the sentence when a Rename meets a name already used', async () => {
    const user = userEvent.setup();
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [made('Garage')] }),
      'GET /boards/{key}': () => board({ key: 'garage' }),
      'GET /modules': () => moduleList({ modules: [], widgets: [] }),
      'PUT /made-boards/{key}': () => refuse(409, 'There is already a board called Workshop.'),
    });
    open('/boards/garage');
    await user.click(await screen.findByRole('button', { name: 'Board' }));
    const name = screen.getByRole('textbox', { name: /Name/ });
    await user.clear(name);
    await user.type(name, 'Workshop');
    await user.click(screen.getByRole('button', { name: 'Rename' }));
    expect(
      await screen.findByText('There is already a board called Workshop.'),
    ).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: /Name/ })).toHaveValue('Workshop');
  });

  it('goes to Today when the board it was showing is no longer sent', async () => {
    let boards = [made('Garage')];
    const { client } = (() => {
      stubApi({
        'GET /session': () => parentSession,
        'GET /made-boards': () => ({ boards }),
        'GET /boards/{key}': () => board({ key: 'garage' }),
        'GET /modules': () => moduleList(),
      });
      return { client: open('/boards/garage').client };
    })();
    expect(await screen.findByRole('heading', { name: 'Garage' })).toBeInTheDocument();
    boards = [];
    await client.invalidateQueries({ queryKey: qk.dashboard.all() });
    expect(await screen.findByText('Gone to the start')).toBeInTheDocument();
  });

  it('opens a board just made arranging once, and not again on a reload', async () => {
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [made('Garage')] }),
      'GET /boards/{key}': () => board({ key: 'garage', canArrange: true }),
      'GET /modules': () => moduleList({ modules: [], widgets: [] }),
    });
    renderUi(
      <Routes>
        <Route
          path="/start"
          element={<Navigate to="/boards/garage" state={{ isNew: true }} replace />}
        />
        <Route
          path="/boards/:key"
          element={
            <>
              <MadeBoardPage />
              <Mark />
            </>
          }
        />
      </Routes>,
      { route: '/start' },
    );
    expect(await screen.findByRole('button', { name: 'Done' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    expect(await screen.findByText('no mark')).toBeInTheDocument();
  });
});

function Mark() {
  const { state } = useLocation() as { state: { isNew?: boolean } | null };
  return <p>{state === null ? 'no mark' : 'marked'}</p>;
}
