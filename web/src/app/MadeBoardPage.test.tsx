import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Navigate, Route, Routes, useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import type { MadeBoard } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  goal,
  goalList,
  madeBoard,
  moduleList,
  moneyCategoryKind,
  project,
  projectChanged,
  projectList,
  projectListAway,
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

async function openBoardMenu(user: ReturnType<typeof userEvent.setup>) {
  open('/boards/game');
  await waitFor(() => {
    expect(screen.getByRole('button', { name: 'Board' })).toHaveAttribute('aria-haspopup', 'menu');
  });
  await user.click(screen.getByRole('button', { name: 'Board' }));
}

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

  const tasksTile = {
    id: 'lists.list:1',
    widget: 'lists.list',
    size: '6x3',
    settings: { listId: 9 },
  };
  const wishTile = {
    id: 'lists.list:l13',
    widget: 'lists.list',
    size: '2x2',
    settings: { listId: 13 },
  };
  const gameLists = [
    projectList({ listId: 9, name: 'Game night', isTasks: true }),
    projectList({ listId: 13, name: 'Wish list', isTasks: false }),
  ];

  function stubLists(items: unknown[], sent: unknown[], boardFails = 0) {
    let fails = boardFails;
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
      'GET /boards/{key}': () => board({ key: 'game', items: items as never }),
      'GET /modules': () => moduleList(),
      'GET /projects': () => ({
        projects: [
          project({
            id: 4,
            name: 'Game night',
            boardKey: 'game',
            lists: gameLists,
            putAwayLists: [projectListAway()],
          }),
        ],
      }),
      'POST /projects/{id}/lists/{listId}/back': ({ path }) => {
        sent.push({ back: path['listId'] });
        return projectList({ listId: 15, name: 'Snacks', isTasks: false });
      },
      'POST /projects/{id}/lists': ({ path, body }) => {
        sent.push({ add: path['id'], body });
        return projectList({ listId: 14, name: body.name, isTasks: false });
      },
      'PATCH /projects/{id}/lists/{listId}': ({ path, body }) => {
        sent.push({ rename: path['listId'], body });
        return projectList({ listId: 13, name: body.name, isTasks: false });
      },
      'DELETE /projects/{id}/lists/{listId}': ({ path }) => {
        sent.push({ away: path['listId'] });
      },
      'PUT /boards/{key}': ({ body }) => {
        sent.push({ board: body.items.map((item) => `${item.id} ${item.size}`) });
        if (fails > 0) {
          fails -= 1;
          return refuse(409, 'The board changed on another screen');
        }
        return board({ key: 'game', items: body.items });
      },
    });
  }

  it('adds a list and places its tile at the end of the board', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubLists([tasksTile], sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Add a list' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a list' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Name' }), ' Snacks ');
    await user.click(within(dialog).getByRole('button', { name: 'Add list' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { add: '4', body: { name: 'Snacks' } },
        { board: ['lists.list:1 4x3', 'lists.list:l14 2x3'] },
      ]);
    });
  });

  it('adds a list whose rows take a price', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubLists([tasksTile], sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Add a list' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a list' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Name' }), 'Gear');
    await user.click(within(dialog).getByRole('switch', { name: 'Prices' }));
    await user.click(within(dialog).getByRole('button', { name: 'Add list' }));
    await waitFor(() => {
      expect(sent[0]).toEqual({ add: '4', body: { name: 'Gear', usesPrice: true } });
    });
  });

  it('says when the new tile did not save, and tries again', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubLists([tasksTile], sent, 1);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Add a list' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a list' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Name' }), 'Snacks');
    await user.click(within(dialog).getByRole('button', { name: 'Add list' }));
    const alert = await within(dialog).findByRole('alert');
    expect(alert).toHaveTextContent('The board did not save');
    expect(alert).toHaveTextContent('The board changed on another screen');
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add a list' })).not.toBeInTheDocument();
    });
    expect(sent.filter((line) => 'board' in (line as object))).toHaveLength(2);
  });

  it('says when a tile did not leave the board after a list is put away', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubLists([tasksTile, wishTile], sent, 1);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Lists' }));
    const dialog = await screen.findByRole('dialog', { name: 'Lists' });
    await user.click(within(dialog).getByRole('button', { name: 'Put away' }));
    const confirm = await screen.findByRole('dialog', { name: 'Put away Wish list?' });
    await user.click(within(confirm).getByRole('button', { name: 'Put away' }));
    const lists = await screen.findByRole('dialog', { name: 'Lists' });
    expect(await within(lists).findByRole('alert')).toHaveTextContent('The board did not save');
  });

  it('renames a list from Lists', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubLists([tasksTile, wishTile], sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Lists' }));
    const dialog = await screen.findByRole('dialog', { name: 'Lists' });
    expect(within(dialog).queryByText('Game night')).not.toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Rename' }));
    const form = await screen.findByRole('dialog', { name: 'Rename Wish list' });
    const name = within(form).getByRole('textbox', { name: 'Name' });
    await user.clear(name);
    await user.type(name, 'Gifts');
    await user.click(within(form).getByRole('button', { name: 'Rename' }));
    await waitFor(() => {
      expect(sent).toEqual([{ rename: '13', body: { name: 'Gifts' } }]);
    });
  });

  it('puts a list away after asking, and takes its tile off the board', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubLists([tasksTile, wishTile], sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Lists' }));
    const dialog = await screen.findByRole('dialog', { name: 'Lists' });
    await user.click(within(dialog).getByRole('button', { name: 'Put away' }));
    const confirm = await screen.findByRole('dialog', { name: 'Put away Wish list?' });
    await user.click(within(confirm).getByRole('button', { name: 'Put away' }));
    await waitFor(() => {
      expect(sent).toEqual([{ away: '13' }, { board: ['lists.list:1 6x3'] }]);
    });
  });

  it('reopens a put-away list and puts its tile back on the board', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubLists([tasksTile], sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Lists' }));
    const dialog = await screen.findByRole('dialog', { name: 'Lists' });
    expect(within(dialog).getByText('Snacks')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Reopen' }));
    await waitFor(() => {
      expect(sent).toEqual([{ back: '15' }, { board: ['lists.list:1 4x3', 'lists.list:l15 2x3'] }]);
    });
  });

  it('offers Lists only when a project has more than its tasks list', async () => {
    const user = userEvent.setup();
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
      'GET /boards/{key}': () => board({ key: 'game' }),
      'GET /modules': () => moduleList(),
      'GET /projects': () => ({
        projects: [project({ id: 4, name: 'Game night', boardKey: 'game' })],
      }),
    });
    await openBoardMenu(user);
    expect(await screen.findByRole('menuitem', { name: 'Add a list' })).toBeInTheDocument();
    expect(screen.queryByRole('menuitem', { name: 'Lists' })).not.toBeInTheDocument();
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

function stubGoals(items: unknown[], linked: number[], sent: unknown[]) {
  stubApi({
    'GET /session': () => parentSession,
    'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
    'GET /boards/{key}': () => board({ key: 'game', items: items as never }),
    'GET /modules': () => moduleList(),
    'GET /projects': () => ({
      projects: [
        project({
          id: 4,
          name: 'Game night',
          boardKey: 'game',
          goals: linked.map((seriesId) => ({ seriesId })),
        }),
      ],
    }),
    'GET /goals': () =>
      goalList({
        goals: [
          goal({ id: 1, seriesId: 21, title: 'Paint both rooms' }),
          goal({ id: 2, seriesId: 22, title: 'Learn to swim' }),
          goal({ id: 3, seriesId: 23, title: 'Run a 5k', state: 'done' }),
        ],
      }),
    'POST /projects/{id}/goals': ({ path, body }) => {
      sent.push({ link: path['id'], body });
    },
    'DELETE /projects/{id}/goals/{seriesId}': ({ path }) => {
      sent.push({ unlink: path['seriesId'] });
    },
    'PUT /boards/{key}': ({ body }) => {
      sent.push({ board: body.items.map((item) => `${item.id} ${item.size}`) });
      return board({ key: 'game', items: body.items });
    },
  });
}

describe('the goals a project links', () => {
  const tasksTile = {
    id: 'lists.list:1',
    widget: 'lists.list',
    size: '4x3',
    settings: { listId: 9 },
  };
  const goalTile = {
    id: 'goals.goal:21',
    widget: 'goals.goal',
    size: '2x1',
    settings: { seriesId: 21 },
  };

  it('links a goal still going and places its tile', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubGoals([tasksTile], [], sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Link a goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Link a goal' });
    const pick = await within(dialog).findByRole('combobox', { name: 'Goal' });
    await waitFor(() => {
      expect(within(pick).getByRole('option', { selected: true })).toHaveTextContent(
        'Paint both rooms',
      );
    });
    expect(within(pick).queryByRole('option', { name: 'Run a 5k' })).not.toBeInTheDocument();
    await user.selectOptions(pick, 'Learn to swim');
    await user.click(within(dialog).getByRole('button', { name: 'Link' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { link: '4', body: { seriesId: 22 } },
        { board: ['lists.list:1 4x3', 'goals.goal:22 2x1'] },
      ]);
    });
  });

  it('unlinks a goal and takes its tile off the board', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubGoals([tasksTile, goalTile], [21], sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Link a goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Link a goal' });
    expect(await within(dialog).findByText('Paint both rooms')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Unlink' }));
    await waitFor(() => {
      expect(sent).toEqual([{ unlink: '21' }, { board: ['lists.list:1 4x3'] }]);
    });
  });
});

function stubMoney(
  items: unknown[],
  linked: { ref: string; isGone?: boolean } | undefined,
  sent: unknown[],
) {
  stubApi({
    'GET /session': () => parentSession,
    'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
    'GET /boards/{key}': () => board({ key: 'game', items: items as never }),
    'GET /modules': () => moduleList(),
    'GET /projects': () => ({
      projects: [
        project({ id: 4, name: 'Game night', boardKey: 'game', ...(linked && { money: linked }) }),
      ],
    }),
    'GET /money/categories': () => ({
      categories: [
        moneyCategoryKind({ id: 'money.category.c1', name: 'Groceries' }),
        moneyCategoryKind({ id: 'money.category.c2', name: "Kids' rooms" }),
      ],
    }),
    'PUT /projects/{id}/money': ({ path, body }) => {
      sent.push({ link: path['id'], body });
    },
    'DELETE /projects/{id}/money/{ref}': ({ path }) => {
      sent.push({ unlink: path['ref'] });
    },
    'PUT /boards/{key}': ({ body }) => {
      sent.push({ board: body.items.map((item) => `${item.id} ${item.size}`) });
      return board({ key: 'game', items: body.items });
    },
  });
}

describe('the budget a project links', () => {
  const tasksTile = {
    id: 'lists.list:1',
    widget: 'lists.list',
    size: '4x3',
    settings: { listId: 9 },
  };
  const budgetTile = {
    id: 'money.linked:c2',
    widget: 'money.linked',
    size: '2x1',
    settings: { ref: 'c2' },
  };

  it('links a budget and places its tile', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubMoney([tasksTile], undefined, sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Link a budget' }));
    const dialog = await screen.findByRole('dialog', { name: 'Link a budget' });
    const pick = await within(dialog).findByRole('combobox', { name: 'Budget' });
    await waitFor(() => {
      expect(within(pick).getByRole('option', { selected: true })).toHaveTextContent('Groceries');
    });
    await user.selectOptions(pick, "Kids' rooms");
    await user.click(within(dialog).getByRole('button', { name: 'Link' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { link: '4', body: { ref: 'c2' } },
        { board: ['lists.list:1 4x3', 'money.linked:c2 2x1'] },
      ]);
    });
  });

  it.each([
    { name: 'unlinks a budget', isGone: false, shown: "Kids' rooms", press: 'Unlink' },
    {
      name: 'clears a budget gone from Money',
      isGone: true,
      shown: 'No longer in Money',
      press: 'Clear',
    },
  ])('$name and takes its tile off the board', async ({ isGone, shown, press }) => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    stubMoney([tasksTile, budgetTile], { ref: 'c2', isGone }, sent);
    await openBoardMenu(user);
    await user.click(await screen.findByRole('menuitem', { name: 'Link a budget' }));
    const dialog = await screen.findByRole('dialog', { name: 'Link a budget' });
    expect(await within(dialog).findByText(shown)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: press }));
    await waitFor(() => {
      expect(sent).toEqual([{ unlink: 'c2' }, { board: ['lists.list:1 4x3'] }]);
    });
  });
});
