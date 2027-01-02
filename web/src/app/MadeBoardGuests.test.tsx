import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';
import type { Project } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  madeBoard,
  moduleList,
  peopleContact,
  project,
  projectGuest,
  session,
} from '@/test/wireFixtures';
import { MadeBoardPage } from './MadeBoardPage';

const parentSession = session({ kind: 'pin', personId: 1, canAdmin: true });

const people = [
  peopleContact({ id: 11, name: 'Grandma Rose' }),
  peopleContact({ id: 12, name: 'Uncle Sam' }),
  peopleContact({ id: 13, name: 'Neighbor Pat' }),
];

function serve(guests: Project['guests'], sent: unknown[] = []) {
  stubApi({
    'GET /session': () => parentSession,
    'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
    'GET /boards/{key}': () => board({ key: 'game' }),
    'GET /modules': () => moduleList(),
    'GET /projects': () => ({
      projects: [
        project({ id: 4, name: 'Game night', boardKey: 'game', ...(guests && { guests }) }),
      ],
    }),
    'GET /contacts': () => ({ contacts: people }),
    'PUT /boards/{key}': ({ body }) => {
      sent.push({ board: body.items.map((item) => item.id) });
      return board({ key: 'game' });
    },
    'POST /projects/{id}/guests': ({ path, body }) => {
      sent.push({ add: path['id'], body });
    },
    'DELETE /projects/{id}/guests/{contactId}': ({ path }) => {
      sent.push({ remove: path['contactId'] });
    },
  });
  return renderUi(
    <Routes>
      <Route path="/boards/:key" element={<MadeBoardPage />} />
    </Routes>,
    { route: '/boards/game' },
  );
}

async function openGuests(user: ReturnType<typeof userEvent.setup>) {
  await waitFor(() => {
    expect(screen.getByRole('button', { name: 'Board' })).toHaveAttribute('aria-haspopup', 'menu');
  });
  await user.click(screen.getByRole('button', { name: 'Board' }));
  await user.click(await screen.findByRole('menuitem', { name: 'Guests' }));
  return screen.findByRole('dialog', { name: 'Guests' });
}

describe('the Guests dialog', () => {
  it('adds a person with a tap and removes them with another', async () => {
    const user = userEvent.setup();
    const sent: unknown[] = [];
    serve([projectGuest()], sent);
    const dialog = await openGuests(user);
    const rose = await within(dialog).findByRole('button', { name: /Grandma Rose/ });
    expect(rose).toHaveAttribute('aria-pressed', 'true');
    await user.click(within(dialog).getByRole('button', { name: /Uncle Sam/ }));
    await user.click(rose);
    await waitFor(() => {
      expect(sent).toEqual([
        { add: '4', body: { contactId: 12 } },
        { board: ['projects.coming'] },
        { remove: '11' },
      ]);
    });
  });

  it('says why a project that is over keeps its guests', async () => {
    const user = userEvent.setup();
    stubApi({
      'GET /session': () => parentSession,
      'GET /made-boards': () => ({ boards: [madeBoard({ key: 'game', name: 'Game night' })] }),
      'GET /boards/{key}': () => board({ key: 'game' }),
      'GET /modules': () => moduleList(),
      'GET /projects': () => ({
        projects: [project({ id: 4, name: 'Game night', boardKey: 'game', state: 'over' })],
      }),
      'GET /contacts': () => ({ contacts: people }),
      'POST /projects/{id}/guests': () => refuse(409, 'The project is over. Bring it back first.'),
    });
    renderUi(
      <Routes>
        <Route path="/boards/:key" element={<MadeBoardPage />} />
      </Routes>,
      { route: '/boards/game' },
    );
    const dialog = await openGuests(user);
    await user.click(await within(dialog).findByRole('button', { name: /Uncle Sam/ }));
    expect(
      await within(dialog).findByText('The project is over. Bring it back first.'),
    ).toBeInTheDocument();
  });

  it('searches when there are many people', async () => {
    const user = userEvent.setup();
    const many = Array.from({ length: 10 }, (_, index) =>
      peopleContact({ id: 20 + index, name: `Friend ${String(index)}` }),
    );
    people.push(...many);
    serve(undefined);
    const dialog = await openGuests(user);
    await user.type(
      await within(dialog).findByRole('textbox', { name: 'Search people' }),
      'Friend 3',
    );
    expect(within(dialog).getByRole('button', { name: /Friend 3/ })).toBeInTheDocument();
    expect(within(dialog).queryByRole('button', { name: /Uncle Sam/ })).not.toBeInTheDocument();
    people.length = 3;
  });
});
