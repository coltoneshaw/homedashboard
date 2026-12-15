import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { integration, integrationRun, personList } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

const everything = [
  integrationRun({
    id: 3,
    key: 'google_calendar',
    name: 'Google Calendar',
    isOk: false,
    failure: 'It did not answer.',
    fetched: 0,
    changed: 0,
    personId: 2,
    tookMs: 10_200,
  }),
  integrationRun({
    id: 2,
    key: 'budget',
    name: 'Budget',
    cause: 'manual',
    fetched: 208,
    changed: 4,
  }),
  integrationRun({ id: 1, key: 'budget', name: 'Budget', cause: 'check', fetched: 0, changed: 0 }),
];

function stubLogs(asked: string[]) {
  stubApi({
    'GET /modules': () => ({ modules: [] }),
    'GET /people': () => personList(),
    'GET /integrations': () => ({
      integrations: [
        integration({ key: 'google_calendar', name: 'Google Calendar' }),
        integration({ key: 'budget', name: 'Budget' }),
      ],
    }),
    'GET /integration-runs': ({ query }) => {
      asked.push(query.toString());
      const key = query.get('key');
      const result = query.get('result');
      const limit = Number(query.get('limit'));
      const runs = everything.filter(
        (run) =>
          (key === null || run.key === key) && (result === null || run.isOk === (result === 'ok')),
      );
      // Pretend there is always an older page until 100 are asked for.
      return { runs, hasMore: limit < 100 };
    },
  });
}

describe('LogsAdmin', () => {
  it('lists every fetch, newest first, with how each went', async () => {
    stubLogs([]);
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    const rows = await screen.findAllByRole('row');
    expect(rows).toHaveLength(4);
    expect(rows[1]).toHaveTextContent('Google Calendar');
    expect(rows[1]).toHaveTextContent('On its timer');
    expect(rows[1]).toHaveTextContent('Haley');
    expect(rows[1]).toHaveTextContent('Failed');
    expect(rows[1]).toHaveTextContent('It did not answer.');
    expect(rows[1]).toHaveTextContent('10.2 s');
    expect(rows[2]).toHaveTextContent('Budget');
    expect(rows[2]).toHaveTextContent('Asked for');
    expect(rows[2]).toHaveTextContent('Worked');
    expect(rows[2]).toHaveTextContent('208');
    expect(rows[2]).toHaveTextContent('420 ms');
    expect(rows[3]).toHaveTextContent('A check');
  });

  it('narrows to a service and a result, asks for older ones, and widens again', async () => {
    const asked: string[] = [];
    stubLogs(asked);
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    await screen.findAllByRole('row');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Service' }), 'Budget');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Result' }), 'Failed');
    expect(await screen.findByText('Nothing matches.')).toBeVisible();

    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Result' }), 'Worked');
    expect(await screen.findAllByText('Budget', { selector: 'td' })).toHaveLength(2);
    expect(screen.queryByText('Google Calendar', { selector: 'td' })).toBeNull();

    await userEvent.click(screen.getByRole('button', { name: 'Show older' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Show everything' }));
    expect(await screen.findByText('Google Calendar', { selector: 'td' })).toBeVisible();
    expect(asked).toEqual(
      expect.arrayContaining([
        'limit=50',
        'limit=50&key=budget&result=failed',
        'limit=50&key=budget&result=ok',
        'limit=100&key=budget&result=ok',
      ]),
    );
  });

  it('opens already narrowed from a link', async () => {
    const asked: string[] = [];
    stubLogs(asked);
    renderUi(<AdminPage />, { route: '/logs?integration=google_calendar', surface: 'admin' });
    const rows = await screen.findAllByRole('row');
    expect(rows).toHaveLength(2);
    expect(asked).toEqual(['limit=50&key=google_calendar']);
    expect(screen.getByRole('combobox', { name: 'Service' })).toHaveValue('google_calendar');
  });
});
