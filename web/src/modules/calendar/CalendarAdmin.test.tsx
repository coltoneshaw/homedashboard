import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderAdmin } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { calendarFeed, moduleSettings } from '@/test/wireFixtures';
import { holdWrites } from '@/test/holdWrites';
import { calendarModule } from './module';

function settingsServer(sent: unknown[], answer?: () => Response): Stubs {
  return {
    'GET /calendar/feeds': () => ({ feeds: [] }),
    'GET /modules/{id}/settings': () =>
      moduleSettings({
        settings: { monthView: 'rolling', leaveAlert: true, leaveMinutes: 30 },
      }),
    'PUT /modules/{id}/settings': ({ body }) => {
      sent.push(body);
      return answer ? answer() : body;
    },
  };
}

async function minutesField() {
  await waitFor(() => {
    expect(screen.getByRole('combobox', { name: 'Month view' })).toHaveValue('rolling');
  });
  return screen.findByRole('textbox', { name: /Minutes before it starts/ });
}

describe('CalendarAdmin', () => {
  it('lists the calendars that were found, with whose each is and what it shows', async () => {
    renderAdmin(calendarModule, 'calendar', {
      api: {
        'GET /calendar/feeds': () => ({
          feeds: [
            calendarFeed({ id: 1, name: 'Family', shows: 'everything', eventCount: 88 }),
            calendarFeed({ id: 2, name: 'Work', shows: 'hidden', personId: 1 }),
          ],
        }),
      },
    });
    const [, family, work] = await screen.findAllByRole('row');
    expect(family).toHaveTextContent('Family');
    expect(family).toHaveTextContent('Everyone');
    expect(family).toHaveTextContent('Everything');
    expect(family).toHaveTextContent('Alex');
    expect(family).toHaveTextContent('88');
    expect(family).toHaveTextContent('Allowed');
    expect(work).toHaveTextContent('Hidden');
    expect(work).toHaveTextContent('Not read');
  });

  it('says where calendars come from when there are none', async () => {
    renderAdmin(calendarModule, 'calendar', {
      api: { 'GET /calendar/feeds': () => ({ feeds: [] }) },
    });
    expect(
      await screen.findByText('No calendars yet. Connect Google Calendar under Integrations.'),
    ).toBeVisible();
  });

  it('saves what a calendar shows', async () => {
    const saved: unknown[] = [];
    let work = calendarFeed({ id: 2, name: 'Work', shows: 'hidden', personId: 1 });
    renderAdmin(calendarModule, 'calendar', {
      api: {
        'GET /calendar/feeds': () => ({ feeds: [work] }),
        'PUT /calendar/feeds/{id}': ({ path, body }) => {
          saved.push([path['id'], body]);
          work = { ...work, shows: body.shows };
          return work;
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Work' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Work' }));
    await userEvent.selectOptions(
      dialog.getByRole('combobox', { name: 'On the wall' }),
      'Busy only',
    );
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    expect(await screen.findByRole('cell', { name: 'Busy only' })).toBeVisible();
    expect(saved).toEqual([['2', { shows: 'busy', personId: 1 }]]);
  });

  it('two quick taps on Save send one request, for a calendar and for the month view', async () => {
    const sent: string[] = [];
    renderAdmin(calendarModule, 'calendar', {
      api: {
        'GET /calendar/feeds': () => ({
          feeds: [calendarFeed({ id: 2, name: 'Work', shows: 'hidden', personId: 1 })],
        }),
        'GET /modules/{id}/settings': () => moduleSettings({ settings: { monthView: 'calendar' } }),
        'PUT /calendar/feeds/{id}': () => {
          sent.push('feed');
          return calendarFeed({ id: 2, name: 'Work' });
        },
        'PUT /modules/{id}/settings': ({ body }) => {
          sent.push('month');
          return body;
        },
      },
    });
    const { release } = holdWrites();
    const month = await screen.findByRole('combobox', { name: 'Month view' });
    await userEvent.selectOptions(month, 'Rolling');
    const save = month.closest('form');
    if (!save) throw new Error('the month view is not a form');
    const saveMonth = within(save).getByRole('button', { name: 'Save' });
    await userEvent.click(saveMonth);
    await userEvent.click(saveMonth);
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Work' }));
    const dialog = within(await screen.findByRole('dialog', { name: 'Edit Work' }));
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
    release();
    await waitFor(() => {
      expect(sent.toSorted((a, b) => a.localeCompare(b))).toEqual(['feed', 'month']);
    });
  });

  it('turns on the time to leave notice with its minutes and sends all the settings back', async () => {
    const saved: unknown[] = [];
    renderAdmin(calendarModule, 'calendar', {
      api: {
        'GET /calendar/feeds': () => ({ feeds: [] }),
        'GET /modules/{id}/settings': () => moduleSettings({ settings: { monthView: 'rolling' } }),
        'PUT /modules/{id}/settings': ({ body }) => {
          saved.push(body);
          return body;
        },
      },
    });
    // The saved settings arrive after the first draw: wait for them before touching the form.
    await waitFor(() => {
      expect(screen.getByRole('combobox', { name: 'Month view' })).toHaveValue('rolling');
    });
    const alert = screen.getByRole('switch', { name: /Time to leave/ });
    // The minutes are asked only once the notice is on.
    expect(screen.queryByRole('textbox', { name: /Minutes before it starts/ })).toBeNull();
    await userEvent.click(alert);
    const minutes = await screen.findByRole('textbox', { name: /Minutes before it starts/ });
    expect(minutes).toHaveValue('30');
    await userEvent.clear(minutes);
    await userEvent.type(minutes, '45');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(saved).toEqual([
        { settings: { monthView: 'rolling', leaveAlert: true, leaveMinutes: 45 } },
      ]);
    });
  });

  it.each([
    { status: 403, sentence: 'This needs a parent.' },
    { status: 409, sentence: 'There is no such person.' },
  ])(
    "shows the server's sentence when saving a calendar is refused ($status)",
    async ({ status, sentence }) => {
      renderAdmin(calendarModule, 'calendar', {
        api: {
          'GET /calendar/feeds': () => ({
            feeds: [calendarFeed({ id: 2, name: 'Work', shows: 'hidden', personId: 1 })],
          }),
          'PUT /calendar/feeds/{id}': () => refuse(status, sentence),
        },
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Edit Work' }));
      const dialog = within(await screen.findByRole('dialog', { name: 'Edit Work' }));
      await userEvent.click(dialog.getByRole('button', { name: 'Save' }));
      expect(await screen.findByText(sentence)).toBeVisible();
    },
  );

  it("shows the server's sentence when the settings are refused", async () => {
    const sent: unknown[] = [];
    renderAdmin(calendarModule, 'calendar', {
      api: settingsServer(sent, () => refuse(403, 'This needs a parent.')),
    });
    await minutesField();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('This needs a parent.')).toBeVisible();
    expect(sent).toHaveLength(1);
  });

  it('two quick taps on Save send the settings once', async () => {
    const sent: unknown[] = [];
    renderAdmin(calendarModule, 'calendar', { api: settingsServer(sent) });
    await minutesField();
    const { release } = holdWrites();
    const save = screen.getByRole('button', { name: 'Save' });
    await userEvent.click(save);
    await userEvent.click(save);
    release();
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
  });

  it.each([{ minutes: '4' }, { minutes: '181' }])(
    'refuses $minutes minutes in the form and sends nothing',
    async ({ minutes }) => {
      const sent: unknown[] = [];
      renderAdmin(calendarModule, 'calendar', { api: settingsServer(sent) });
      const field = await minutesField();
      await userEvent.clear(field);
      await userEvent.type(field, minutes);
      await userEvent.click(screen.getByRole('button', { name: 'Save' }));
      await waitFor(() => {
        expect(field).toBeInvalid();
      });
      expect(sent).toHaveLength(0);
    },
  );
});
