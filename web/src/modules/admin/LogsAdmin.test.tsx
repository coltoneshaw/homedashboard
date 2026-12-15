import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { logEntry, logFact, logStep, personList } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

const everything = [
  logEntry({
    id: 4,
    module: 'calendar',
    moduleName: 'Calendar',
    subject: 'google_calendar',
    title: 'Read Google Calendar',
    isOk: false,
    detail: 'It answered and would not allow it.',
    personId: 2,
    tookMs: 10_200,
    facts: [logFact({ label: 'Why', value: 'It was due' })],
    steps: [
      logStep({
        label: 'GET www.googleapis.com/calendar/v3/users/me/calendarList',
        result: '403',
        isOk: false,
        note: 'PERMISSION_DENIED Google Calendar API has not been used in this project.',
      }),
    ],
  }),
  logEntry({
    id: 3,
    module: 'money',
    moduleName: 'Money',
    subject: 'budget',
    title: 'Read Budget',
    facts: [logFact({ value: '208' }), logFact({ label: 'Changed', value: '4' })],
    steps: [logStep({ label: 'GET api.ynab.com/v1/budgets/last-used/months/2026-12-01' })],
  }),
  logEntry({
    id: 2,
    module: 'money',
    moduleName: 'Money',
    subject: 'budget',
    title: 'Read Budget',
    isQuiet: true,
    startedAt: '2026-12-13T16:05:00Z',
    facts: [logFact({ value: '208' }), logFact({ label: 'Changed', value: '0' })],
  }),
];

function stubLogs(asked: string[] = []) {
  stubApi({
    'GET /modules': () => ({ modules: [] }),
    'GET /people': () => personList(),
    'GET /logs': ({ query }) => {
      asked.push(query.toString());
      const from = query.get('module');
      const about = query.get('subject');
      const result = query.get('result');
      const entries = everything.filter(
        (entry) =>
          (from === null || entry.module === from) &&
          (about === null || entry.subject === about) &&
          (result === null || (result === 'ok' ? entry.isOk : !entry.isOk)) &&
          (query.get('routine') === 'true' || !entry.isQuiet),
      );
      // Pretend there is always an older page until 100 are asked for.
      return { entries, hasMore: Number(query.get('limit')) < 100 };
    },
  });
}

describe('LogsAdmin', () => {
  it('says what was done and how it went, and leaves routine runs out', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    const today = within(await screen.findByRole('region', { name: 'Today' }));
    const failed = today.getByRole('button', { name: /Read Google Calendar as Haley/ });
    expect(failed).toHaveTextContent('Failed');
    expect(failed).toHaveTextContent('It answered and would not allow it. · 1 call · 10.2 s');
    const worked = today.getByRole('button', { name: /Read Budget/ });
    expect(worked).toHaveTextContent('Worked');
    expect(worked).toHaveTextContent('Fetched 208 · Changed 4 · 1 call · 420 ms');
    // Yesterday's run changed nothing, so it is not here yet.
    expect(screen.queryByRole('region', { name: 'Yesterday' })).toBeNull();

    await userEvent.click(screen.getByRole('switch', { name: /Show routine runs/ }));
    const yesterday = within(await screen.findByRole('region', { name: 'Yesterday' }));
    expect(yesterday.getByRole('button', { name: /Read Budget/ })).toHaveTextContent('Changed 0');
  });

  it('opens an entry to the calls it made and what the service said', async () => {
    stubLogs();
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    await userEvent.click(
      await screen.findByRole('button', { name: /Read Google Calendar as Haley/ }),
    );
    const call = await screen.findByRole('rowheader', {
      name: 'GET www.googleapis.com/calendar/v3/users/me/calendarList',
    });
    const row = call.closest('tr');
    expect(row).toHaveTextContent('403');
    expect(row).toHaveTextContent('Google Calendar API has not been used in this project.');
    const said = within(screen.getAllByRole('list', { name: 'What it said' })[0] ?? document.body);
    expect(said.getByText('It was due')).toBeVisible();
    expect(said.getByText('Calendar')).toBeVisible();
  });

  it('narrows to a part and a result, asks for older ones, and widens again', async () => {
    const asked: string[] = [];
    stubLogs(asked);
    renderUi(<AdminPage />, { route: '/logs', surface: 'admin' });
    await screen.findByRole('button', { name: /Read Budget/ });
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'From' }), 'Money');
    await userEvent.selectOptions(
      screen.getByRole('combobox', { name: 'Result' }),
      'Only what failed',
    );
    expect(await screen.findByText(/Nothing to show\./)).toBeVisible();

    await userEvent.selectOptions(
      screen.getByRole('combobox', { name: 'Result' }),
      'Only what worked',
    );
    expect(await screen.findByRole('button', { name: /Read Budget/ })).toBeVisible();
    expect(screen.queryByRole('button', { name: /Read Google Calendar/ })).toBeNull();

    await userEvent.click(screen.getByRole('button', { name: 'Show older' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Show everything' }));
    expect(await screen.findByRole('button', { name: /Read Google Calendar/ })).toBeVisible();
    expect(asked).toEqual(
      expect.arrayContaining([
        'limit=50',
        'limit=50&module=money&result=failed',
        'limit=50&module=money&result=ok',
        'limit=100&module=money&result=ok',
      ]),
    );
  });

  it('opens already narrowed from a link', async () => {
    const asked: string[] = [];
    stubLogs(asked);
    renderUi(<AdminPage />, { route: '/logs?about=google_calendar', surface: 'admin' });
    expect(await screen.findByRole('button', { name: /Read Google Calendar/ })).toBeVisible();
    expect(screen.queryByRole('button', { name: /Read Budget/ })).toBeNull();
    expect(asked).toEqual(['limit=50&subject=google_calendar']);
    expect(
      screen.getByRole('button', { name: 'Showing only google_calendar. Show everything' }),
    ).toBeVisible();
  });
});
