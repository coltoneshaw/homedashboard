import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { logActor, logCall, logEntry, logList, personList } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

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
    caller: 'update-settings',
    subject: '',
    message: 'Request refused',
    method: 'PUT',
    path: '/api/v1/settings',
    status: 403,
    actor: logActor({ kind: 'device', name: 'Kitchen wall', deviceId: 7 }),
    ip: '192.168.1.20',
    requestId: 'abc123def456',
    fields: { operation: 'Change the settings' },
    calls: [],
  }),
  logEntry({
    id: 2,
    module: 'money',
    moduleName: 'Money',
    caller: 'money.sync',
    subject: 'budget',
    message: 'Read Budget',
    actor: logActor({ kind: 'person', name: 'Jo', personId: 2 }),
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
    'GET /modules': () => ({ modules: [], widgets: [] }),
    'GET /people': () => personList(),
    'GET /logs': ({ query }) => {
      asked.push(query.toString());
      const entries = everything.filter(
        (entry) =>
          (query.get('level') ?? '').split(',').includes(entry.level) &&
          (query.get('code') ?? entry.code) === entry.code &&
          (query.get('source') ?? entry.source) === entry.source &&
          (query.get('module') ?? entry.module) === entry.module &&
          (query.get('subject') ?? entry.subject) === entry.subject &&
          `${entry.message} ${entry.requestId}`
            .toLowerCase()
            .includes((query.get('q') ?? '').toLowerCase()),
      );
      // Pretend there is always an older page until 200 are asked for.
      return logList({ entries, hasMore: Number(query.get('limit')) < 200 });
    },
  });
}

/**
The message of each line shown, top to bottom.
*/
async function shown() {
  await screen.findByRole('columnheader', { name: 'Message' });
  return screen.getAllByRole('rowheader').map((cell) => cell.textContent);
}

describe('LogsAdmin', () => {
  it('lists what happened newest first, a column each: when, level, caller, what, who, where', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    const headers = await screen.findAllByRole('columnheader');
    expect(headers.map((header) => header.textContent)).toEqual([
      'Time',
      'Level',
      'Message',
      'Method',
      'Code',
      'Caller',
      'Who',
      'IP',
    ]);
    const [failed, refused, worked] = screen.getAllByRole('row').slice(1);
    const cells = (row: HTMLElement | undefined) =>
      within(row ?? document.body)
        .getAllByRole('cell')
        .map((cell) => cell.textContent);
    expect(cells(failed)).toEqual([
      expect.stringMatching(/^Dec 14 /),
      'error',
      ' ',
      'upstream_refused',
      'calendar.sync',
      'system',
      '',
    ]);
    expect(within(failed ?? document.body).getByRole('rowheader')).toHaveTextContent(
      'Read Google Calendaroutside: GET www.googleapis.com answered 403: outside: refused',
    );
    expect(cells(refused)).toEqual([
      expect.stringMatching(/^Dec 14 /),
      'warn',
      'PUT /api/v1/settings',
      'forbidden',
      'update-settings',
      'Kitchen wall',
      '192.168.1.20',
    ]);
    expect(cells(worked).slice(1, 5)).toEqual(['info', ' ', '', 'money.sync']);
    expect(worked).toHaveTextContent('Jo');
  });

  it('opens a line beside the list: its attributes, its calls and the record as JSON', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    await userEvent.click(await screen.findByRole('rowheader', { name: /Read Google Calendar/ }));
    const panel = within(await screen.findByRole('dialog', { name: 'Read Google Calendar' }));
    expect(panel.getByRole('rowheader', { name: 'code' }).closest('tr')).toHaveTextContent(
      'upstream_refused',
    );
    expect(panel.getByRole('rowheader', { name: 'fetched' }).closest('tr')).toHaveTextContent('12');
    expect(
      panel.getByRole('rowheader', { name: 'Soccer practice' }).closest('tr'),
    ).toHaveTextContent('addedeventSoccer practiceFamily');
    const call = panel.getByRole('rowheader', {
      name: 'GET www.googleapis.com/calendar/v3/users/me/calendarList',
    });
    expect(call.closest('tr')).toHaveTextContent('403');
    expect(call.closest('tr')).toHaveTextContent('PERMISSION_DENIED');
    expect(JSON.parse(panel.getByLabelText('The record as JSON').textContent)).toEqual(
      everything[0],
    );
    expect(panel.getByRole('separator', { name: 'Resize the panel' })).toBeVisible();

    // Another line takes its place; the cross closes it.
    await userEvent.click(screen.getByRole('rowheader', { name: /Request refused/ }));
    const next = within(await screen.findByRole('dialog', { name: 'Request refused' }));
    await userEvent.click(next.getByRole('button', { name: 'Show everything from this request' }));
    expect(screen.getByRole('textbox', { name: 'Search' })).toHaveValue('abc123def456');
    await userEvent.click(screen.getByRole('button', { name: 'Close the panel' }));
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('narrows by ticking levels, by code, source, module and words, and clears', async () => {
    const asked: string[] = [];
    stubLogs(asked);
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    expect(await shown()).toHaveLength(3);
    // Everything but debug is chosen to begin with. Choosing one in the
    // list takes it out or puts it in.
    const levels = screen.getByRole('combobox', { name: 'Level' });
    const toggle = async (name: string) => {
      await userEvent.click(levels);
      await userEvent.click(await screen.findByRole('option', { name, hidden: true }));
    };
    await toggle('info');
    await toggle('warn');
    await screen.findByRole('button', { name: 'Clear filters' });
    await screen.findByRole('columnheader', { name: 'Message' });
    expect(asked).toContain('level=error&limit=100');
    const failures = await shown();
    expect(failures).toHaveLength(1);
    expect(failures[0]).toContain('Read Google Calendar');

    await userEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
    await toggle('debug');
    await screen.findByText('Read Budget again');
    await userEvent.selectOptions(
      screen.getByRole('combobox', { name: 'Error code' }),
      'forbidden',
    );
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Source' }), 'API requests');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Module' }), 'Platform');
    await userEvent.click(await screen.findByRole('button', { name: 'Show older' }));
    expect(await shown()).toEqual(['Request refusedForbidden']);
    expect(asked).toContain(
      'level=debug%2Cinfo%2Cwarn%2Cerror&code=forbidden&source=api&module=platform&limit=200',
    );

    await userEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'Search' }), 'budget');
    await screen.findByRole('button', { name: 'Clear filters' });
    expect(asked).toContain('level=info%2Cwarn%2Cerror&q=budget&limit=100');
    expect(await shown()).toEqual(['Read Budget']);
  });

  it('lets the reader choose the columns from a list', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    const headers = async () => {
      const found = await screen.findAllByRole('columnheader');
      return found.map((header) => header.textContent);
    };
    expect(await headers()).toHaveLength(8);
    await userEvent.click(screen.getByRole('button', { name: 'Columns' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'IP, shown' }));
    await userEvent.click(screen.getByRole('menuitem', { name: 'Took, hidden' }));
    expect(screen.getByRole('menuitem', { name: 'Took, shown' })).toBeVisible();
    expect(await headers()).toEqual([
      'Time',
      'Level',
      'Message',
      'Method',
      'Code',
      'Caller',
      'Who',
      'Took',
    ]);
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
    expect(asked).toEqual(['level=info%2Cwarn%2Cerror&subject=google_calendar&limit=100']);
    expect(
      screen.getByRole('button', { name: 'Showing only google_calendar. Clear filters' }),
    ).toBeVisible();
    expect(screen.getByRole('link', { name: 'Export as JSON Lines' })).toHaveAttribute(
      'href',
      '/api/v1/logs/export?level=info%2Cwarn%2Cerror&subject=google_calendar',
    );
  });

  it('says so when the log cannot be read', async () => {
    stubApi({ 'GET /logs': () => refuse(500, 'The log is out of reach.') });
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    expect(await screen.findByText('Could not load the logs')).toBeVisible();
  });

  it('says nothing has been recorded when the log is empty and not narrowed', async () => {
    stubApi({ 'GET /logs': () => logList({ entries: [] }) });
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    expect(await screen.findByText('Nothing has been recorded yet.')).toBeVisible();
  });
});
