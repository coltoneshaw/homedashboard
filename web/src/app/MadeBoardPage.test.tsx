import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Navigate, Route, Routes, useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import type { MadeBoard } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  madeBoard,
  moduleList,
  project,
  projectChanged,
  projectTemplate,
  session,
} from '@/test/wireFixtures';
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
  it.each([
    { tick: false, sent: ['over'] },
    { tick: true, sent: ['save Game night', 'over'] },
  ])(
    'puts a project away, saving it as a template first when ticked: $tick',
    async ({ tick, sent }) => {
      const user = userEvent.setup();
      const seen: string[] = [];
      stubApi({
        'GET /session': () => parentSession,
        'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
        'GET /boards/{key}': () => board({ key: 'game' }),
        'GET /modules': () => moduleList(),
        'GET /projects': () => ({
          projects: [project({ id: 4, name: 'Game night', boardKey: 'game' })],
        }),
        'POST /projects/{id}/template': ({ body }) => {
          seen.push(`save ${body.name}`);
          return projectTemplate({ id: 9, name: body.name, isSaved: true });
        },
        'PUT /projects/{id}/state': ({ body }) => {
          seen.push(body.state);
          return project({ id: 4, state: body.state });
        },
      });
      open('/boards/game');
      // A project's Board is a menu once the projects are in.
      await waitFor(() => {
        expect(screen.getByRole('button', { name: 'Board' })).toHaveAttribute(
          'aria-haspopup',
          'menu',
        );
      });
      await user.click(screen.getByRole('button', { name: 'Board' }));
      await user.click(await screen.findByRole('menuitem', { name: 'Put away' }));
      const dialog = await screen.findByRole('dialog', { name: 'Put away Game night?' });
      if (tick)
        await user.click(within(dialog).getByRole('switch', { name: 'Save as a template too' }));
      await user.click(within(dialog).getByRole('button', { name: 'Put away' }));
      await waitFor(() => {
        expect(seen).toEqual(sent);
      });
      expect(await screen.findByText('Gone to the start')).toBeVisible();
      expect(screen.queryByRole('dialog')).toBeNull();
    },
  );

  it('clears the day of a project from Change day, and sends only that', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
      'GET /boards/{key}': () => board({ key: 'game' }),
      'GET /modules': () => moduleList(),
      'GET /projects': () => ({
        projects: [
          project({
            id: 4,
            name: 'Game night',
            boardKey: 'game',
            startTime: '18:00',
            endTime: '21:00',
          }),
        ],
      }),
      'PATCH /projects/{id}': ({ path, body }) => {
        sent.push({ id: path['id'], body });
        return projectChanged({ project: project({ id: 4 }) });
      },
    });
    open('/boards/game');
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Board' })).toHaveAttribute(
        'aria-haspopup',
        'menu',
      );
    });
    await user.click(screen.getByRole('button', { name: 'Board' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Change day' }));
    const dialog = await screen.findByRole('dialog', { name: 'Change day' });
    expect(within(dialog).getByText('Starts')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Clear the day' }));
    expect(within(dialog).queryByText('Starts')).not.toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([{ id: '4', body: { clearDay: true } }]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
  });

  it('renames a project as a project, so its list takes the name too', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
      'GET /boards/{key}': () => board({ key: 'game' }),
      'GET /modules': () => moduleList(),
      'GET /projects': () => ({
        projects: [project({ id: 4, name: 'Game night', boardKey: 'game' })],
      }),
      'PATCH /projects/{id}': ({ path, body }) => {
        sent.push({ id: path['id'], body });
        return projectChanged({ project: project({ id: 4, name: 'Games' }) });
      },
    });
    open('/boards/game');
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Board' })).toHaveAttribute(
        'aria-haspopup',
        'menu',
      );
    });
    await user.click(screen.getByRole('button', { name: 'Board' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Rename' }));
    const dialog = await screen.findByRole('dialog', { name: 'Game night' });
    const name = within(dialog).getByRole('textbox', { name: 'Name' });
    await user.clear(name);
    await user.type(name, 'Games');
    await user.click(within(dialog).getByRole('button', { name: 'Rename' }));
    await waitFor(() => {
      expect(sent).toEqual([{ id: '4', body: { name: 'Games' } }]);
    });
  });

  it('waits on Put away while it is sent, so a second press sends nothing', async () => {
    const user = userEvent.setup();
    let sent = 0;
    let release: (() => void) | undefined;
    // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here does not type withResolvers
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
      'GET /boards/{key}': () => board({ key: 'game' }),
      'GET /modules': () => moduleList(),
      'GET /projects': () => ({
        projects: [project({ id: 4, name: 'Game night', boardKey: 'game' })],
      }),
      'POST /projects/{id}/template': ({ body }) => {
        sent += 1;
        return projectTemplate({ id: 9, name: body.name, isSaved: true });
      },
      'PUT /projects/{id}/state': async ({ body }) => {
        await held;
        return project({ id: 4, state: body.state });
      },
    });
    open('/boards/game');
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Board' })).toHaveAttribute(
        'aria-haspopup',
        'menu',
      );
    });
    await user.click(screen.getByRole('button', { name: 'Board' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Put away' }));
    const dialog = await screen.findByRole('dialog', { name: 'Put away Game night?' });
    await user.click(within(dialog).getByRole('switch', { name: 'Save as a template too' }));
    const button = within(dialog).getByRole('button', { name: 'Put away' });
    await user.click(button);
    await waitFor(() => {
      expect(button).toBeDisabled();
    });
    await user.click(button);
    release?.();
    expect(await screen.findByText('Gone to the start')).toBeVisible();
    expect(sent).toBe(1);
  });
});

function Mark() {
  const { state } = useLocation() as { state: { isNew?: boolean } | null };
  return <p>{state === null ? 'no mark' : 'marked'}</p>;
}
