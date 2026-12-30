import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { project, projectTemplate } from '@/test/wireFixtures';
import { renderAdmin } from '@/test/renderUi';
import { projectsModule } from './module';

const projects = () => [
  project({ id: 1, name: 'Game night', state: 'going' }),
  project({ id: 2, name: 'Garage clear out', day: '2027-01-16', state: 'over' }),
];

const templates = () => [
  projectTemplate({ id: 1, name: 'Hosting friends' }),
  projectTemplate({ id: 7, name: 'Our brunch', isSaved: true, rows: 5 }),
];

function serve(sent: unknown[] = []) {
  renderAdmin(projectsModule, 'projects', {
    api: {
      'GET /projects': () => ({ projects: projects() }),
      'GET /projects/templates': () => ({ templates: templates() }),
      'PUT /projects/{id}/state': ({ path, body }) => {
        sent.push(['state', path['id'], body]);
        return project({ id: 2, state: 'going' });
      },
      'PATCH /projects/templates/{id}': ({ path, body }) => {
        sent.push(['rename', path['id'], body]);
        return projectTemplate({ id: 7, isSaved: true });
      },
      'DELETE /projects/templates/{id}': ({ path }) => {
        sent.push(['remove', path['id']]);
      },
    },
  });
}

describe('ProjectsAdmin', () => {
  it.each([
    { list: 'Put away', shown: 'Garage clear out', hidden: 'Game night' },
    { list: 'Your templates', shown: 'Our brunch', hidden: 'Hosting friends' },
  ])('lists in $list only $shown', async ({ list, shown, hidden }) => {
    serve();
    const tables = await screen.findAllByRole('table');
    const table = tables.at(list === 'Put away' ? 0 : 1) ?? document.body;
    expect(await within(table).findByRole('rowheader', { name: shown })).toBeVisible();
    expect(within(table).queryByText(hidden)).toBeNull();
  });

  it('reopens a project put away', async () => {
    const sent: unknown[] = [];
    serve(sent);
    await userEvent.click(await screen.findByRole('button', { name: 'Reopen' }));
    await waitFor(() => {
      expect(sent).toEqual([['state', '2', { state: 'going' }]]);
    });
  });

  it('renames a template', async () => {
    const sent: unknown[] = [];
    serve(sent);
    await userEvent.click(await screen.findByRole('button', { name: 'Rename' }));
    const dialog = await screen.findByRole('dialog', { name: 'Rename' });
    const name = within(dialog).getByRole('textbox', { name: 'Name' });
    await userEvent.clear(name);
    await userEvent.type(name, 'Brunch');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Rename' }));
    await waitFor(() => {
      expect(sent).toEqual([['rename', '7', { name: 'Brunch' }]]);
    });
  });

  it('removes a template after asking', async () => {
    const sent: unknown[] = [];
    serve(sent);
    await userEvent.click(await screen.findByRole('button', { name: 'Remove' }));
    const dialog = await screen.findByRole('dialog', { name: 'Remove Our brunch?' });
    expect(sent).toEqual([]);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(sent).toEqual([['remove', '7']]);
    });
  });
});
