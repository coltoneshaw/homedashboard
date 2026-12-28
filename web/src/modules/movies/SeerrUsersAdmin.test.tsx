import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { SeerrUser, SeerrUserMap } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import { personList, seerrUser } from '@/test/wireFixtures';
import { moviesModule } from './module';

function serverWith(users: SeerrUser[], onPut: () => Response | undefined = () => undefined) {
  const sent: { id: string; body: SeerrUserMap }[] = [];
  const api = {
    'GET /people': () => personList(),
    'GET /movies/seerr-users': () => ({ users }),
    'PUT /movies/seerr-users/{id}': ({
      path,
      body,
    }: {
      path: Record<string, string>;
      body: SeerrUserMap;
    }) => {
      sent.push({ id: path['id'] ?? '', body });
      const refused = onPut();
      if (refused) return refused;
      const user = users.find((one) => String(one.id) === path['id']) ?? seerrUser();
      return {
        id: user.id,
        name: user.name,
        ...(body.personId !== null && { personId: body.personId }),
      };
    },
  };
  return { api, sent };
}

const two = () => [
  seerrUser({ id: 11, name: 'Living room' }),
  seerrUser({ id: 12, name: 'Sam', personId: 2 }),
];

describe('Seerr users admin', () => {
  it('lists the users with the person each one is', async () => {
    renderAdmin(moviesModule, 'seerr-users', { api: serverWith(two()).api });
    const room = await screen.findByRole('combobox', { name: 'Person for Living room' });
    expect(room).toHaveDisplayValue('Nobody');
    expect(screen.getByRole('combobox', { name: 'Person for Sam' })).not.toHaveDisplayValue(
      'Nobody',
    );
  });

  it.each([
    ['picks a person', 'Living room', '2', { personId: 2 }, '11'],
    ['clears a person', 'Sam', '', { personId: null }, '12'],
  ])('%s', async (_name, user, value, body, id) => {
    const server = serverWith(two());
    renderAdmin(moviesModule, 'seerr-users', { api: server.api });
    const picker = await screen.findByRole('combobox', { name: `Person for ${user}` });
    await userEvent.selectOptions(picker, value);
    await waitFor(() => {
      expect(server.sent).toEqual([{ id, body }]);
    });
  });

  it('lets one person be two Seerr users', async () => {
    const server = serverWith(two());
    renderAdmin(moviesModule, 'seerr-users', { api: server.api });
    await userEvent.selectOptions(
      await screen.findByRole('combobox', { name: 'Person for Living room' }),
      '2',
    );
    await waitFor(() => {
      expect(server.sent).toHaveLength(1);
    });
  });

  it('shows the sentence on the row and puts the picker back when a save is refused', async () => {
    const server = serverWith(two(), () => refuse(422, 'That person is not in the family'));
    renderAdmin(moviesModule, 'seerr-users', { api: server.api });
    const picker = await screen.findByRole('combobox', { name: 'Person for Living room' });
    await userEvent.selectOptions(picker, '2');
    expect(await screen.findByText('That person is not in the family')).toBeVisible();
    await waitFor(() => {
      expect(picker).toHaveDisplayValue('Nobody');
    });
  });

  it('says Seerr is not connected, with a way to Integrations', async () => {
    renderAdmin(moviesModule, 'seerr-users', {
      api: {
        'GET /people': () => personList(),
        'GET /movies/seerr-users': () =>
          refuse(409, 'Seerr is not connected. A parent connects it in Admin.'),
      },
    });
    expect(await screen.findByText(/Seerr is not connected\./)).toBeVisible();
    // A plain state: said once, and nothing says it failed.
    expect(screen.getAllByText(/Seerr is not connected/)).toHaveLength(1);
    expect(screen.queryByText(/A parent connects it/)).not.toBeInTheDocument();
    expect(screen.queryByText(/Could not load/)).not.toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Integrations' })).toHaveAttribute(
      'href',
      '/admin/integrations',
    );
  });

  it('says there are no users', async () => {
    renderAdmin(moviesModule, 'seerr-users', { api: serverWith([]).api });
    expect(await screen.findByText('No Seerr users')).toBeVisible();
  });

  it('says what went wrong when the list fails', async () => {
    renderAdmin(moviesModule, 'seerr-users', {
      api: {
        'GET /people': () => personList(),
        'GET /movies/seerr-users': () => refuse(500, 'Something broke'),
      },
    });
    const alert = await screen.findByRole('alert');
    expect(within(alert).getByText('Something broke')).toBeVisible();
  });
});
