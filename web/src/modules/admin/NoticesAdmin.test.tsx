import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { AdminPage } from './AdminPage';

const garage = {
  id: 7,
  type: 'house.garage',
  module: 'house',
  subject: '',
  kind: 'standing',
  level: 'urgent',
  title: 'The garage is open',
  detail: '',
  count: 1,
  createdAt: '2026-12-14T08:00:00Z',
};

describe('NoticesAdmin', () => {
  it('lists what is up, takes one down, and says when nothing is', async () => {
    let up = [garage];
    stubApi({
      'GET /api/v1/modules': () => json({ modules: [] }),
      'GET /api/v1/notices': () => json({ notices: up }),
      'DELETE /api/v1/notices/7': () => {
        up = [];
        return new Response(null, { status: 204 });
      },
    });
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    const row = within(await screen.findByRole('list', { name: 'Notices that are up' }));
    expect(row.getByText('The garage is open')).toBeVisible();
    expect(row.getByText('Urgent')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Take down: The garage is open' }));
    expect(await screen.findByText('Nothing is up')).toBeVisible();
  });

  it('sends a test of each level', async () => {
    const sent: string[] = [];
    stubApi({
      'GET /api/v1/modules': () => json({ modules: [] }),
      'GET /api/v1/notices': () => json({ notices: [] }),
      'POST /api/v1/notices': () => {
        sent.push('test');
        return json({ ...garage, id: 8 + sent.length });
      },
    });
    renderUi(<AdminPage />, { route: '/notices', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Send a test' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Send an urgent test' }));
    expect(sent).toHaveLength(2);
  });
});
