import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { logActor, logCall, logEntry, logList, personList } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

const order = ['debug', 'info', 'warn', 'error'];

const everything = [
  logEntry({
    id: 4,
    level: 'error',
    code: 'upstream_refused',
    error: 'outside: GET www.googleapis.com answered 403: outside: refused',
    module: 'calendar',
    moduleName: 'Calendar',
    caller: 'calendar.sync',
    subject: 'google_calendar',
    message: 'Read Google Calendar',
    durationMs: 10_200,
    calls: [
      logCall({
        request: 'GET www.googleapis.com/calendar/v3/users/me/calendarList',
        status: '403',
        isOk: false,
        note: 'PERMISSION_DENIED',
      }),
    ],
  }),
  logEntry({
    id: 3,
    level: 'warn',
    code: 'forbidden',
    error: 'Forbidden',
    source: 'api',
    module: 'platform',
    moduleName: 'Platform',
    kind: 'update-settings',
    caller: 'platform.update-settings',
    subject: '',
    message: 'Change the settings',
    actor: logActor({ kind: 'device', name: 'Kitchen wall', deviceId: 7 }),
    ip: '192.168.1.20',
    requestId: 'abc123def456',
    fields: { method: 'PUT', path: '/api/v1/settings', status: '403' },
    calls: [],
  }),
  logEntry({
    id: 2,
    module: 'money',
    moduleName: 'Money',
    caller: 'money.sync',
    subject: 'budget',
    message: 'Read Budget',
    actor: logActor({ kind: 'person', name: 'Haley', personId: 2 }),
  }),
  logEntry({
    id: 1,
    level: 'debug',
    module: 'money',
    moduleName: 'Money',
    caller: 'money.sync',
    subject: 'budget',
    message: 'Read Budget again',
  }),
];

function stubLogs(asked: string[] = []) {
  stubApi({
    'GET /modules': () => ({ modules: [] }),
    'GET /people': () => personList(),
    'GET /logs': ({ query }) => {
      asked.push(query.toString());
      const entries = everything.filter(
        (entry) =>
          order.indexOf(entry.level) >= order.indexOf(query.get('level') ?? 'info') &&
          (query.get('code') ?? entry.code) === entry.code &&
          (query.get('source') ?? entry.source) === entry.source &&
          (query.get('module') ?? entry.module) === entry.module &&
          (query.get('subject') ?? entry.subject) === entry.subject &&
          entry.message.toLowerCase().includes((query.get('q') ?? '').toLowerCase()),
      );
      // Pretend there is always an older page until 200 are asked for.
      return logList({ entries, hasMore: Number(query.get('limit')) < 200 });
    },
  });
}

describe('LogsAdmin', () => {
  it('lists what happened newest first: level, what, the error, who and from where', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    const lines = within(await screen.findByRole('list', { name: 'Log entries' })).getAllByRole(
      'listitem',
    );
    expect(lines.map((line) => line.getAttribute('aria-label'))).toEqual([
      'error Read Google Calendar',
      'warn Change the settings',
      'info Read Budget',
    ]);
    expect(lines[0]).toHaveTextContent(
      'upstream_refused: outside: GET www.googleapis.com answered 403: outside: refused',
    );
    expect(lines[0]).toHaveTextContent('calendar.sync · system · 10200 ms');
    expect(lines[1]).toHaveTextContent('forbidden: Forbidden');
    expect(lines[1]).toHaveTextContent('platform.update-settings · Kitchen wall · 192.168.1.20');
    expect(lines[2]).toHaveTextContent('money.sync · Haley');
  });

  it('opens a line to its whole record as JSON', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    await userEvent.click(
      await screen.findByRole('button', { name: 'Show the record of Change the settings' }),
    );
    const record = screen.getByLabelText('The record of Change the settings');
    expect(JSON.parse(record.textContent)).toEqual(everything[1]);
    await userEvent.click(
      screen.getByRole('button', { name: 'Hide the record of Change the settings' }),
    );
    expect(screen.queryByLabelText('The record of Change the settings')).toBeNull();
  });

  it('narrows by level, code, source, module and words, and clears', async () => {
    const asked: string[] = [];
    stubLogs(asked);
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    const shown = async () => {
      const list = await screen.findByRole('list', { name: 'Log entries' });
      return within(list)
        .getAllByRole('listitem')
        .map((line) => line.getAttribute('aria-label'));
    };
    expect(await shown()).toHaveLength(3);

    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Level' }), 'Errors only');
    await screen.findByRole('button', { name: 'Clear filters' });
    expect(await shown()).toEqual(['error Read Google Calendar']);

    await userEvent.selectOptions(
      screen.getByRole('combobox', { name: 'Level' }),
      'Everything, with debug',
    );
    await screen.findByText('Read Budget again');
    await userEvent.selectOptions(
      screen.getByRole('combobox', { name: 'Error code' }),
      'forbidden',
    );
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Source' }), 'API requests');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Module' }), 'Platform');
    await userEvent.click(await screen.findByRole('button', { name: 'Show older' }));
    expect(await shown()).toEqual(['warn Change the settings']);
    expect(asked).toContain('level=debug&code=forbidden&source=api&module=platform&limit=200');

    await userEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'Search' }), 'budget');
    await screen.findByRole('button', { name: 'Clear filters' });
    expect(asked).toContain('level=info&q=budget&limit=100');
    expect(await shown()).toEqual(['info Read Budget']);
  });

  it('says so when nothing matches', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs?code=locked', surface: 'admin' });
    expect(await screen.findByText('Nothing matches.')).toBeVisible();
  });

  it('opens already narrowed from a link, and exports what it is narrowed to', async () => {
    const asked: string[] = [];
    stubLogs(asked);
    renderUi(<AdminPage />, { route: '/logs?about=google_calendar', surface: 'admin' });
    expect(await screen.findByText('Read Google Calendar')).toBeVisible();
    expect(screen.queryByText('Read Budget')).toBeNull();
    expect(asked).toEqual(['level=info&subject=google_calendar&limit=100']);
    expect(
      screen.getByRole('button', { name: 'Showing only google_calendar. Clear filters' }),
    ).toBeVisible();
    expect(screen.getByRole('link', { name: 'Export as JSON Lines' })).toHaveAttribute(
      'href',
      '/api/v1/logs/export?level=info&subject=google_calendar',
    );
  });
});
