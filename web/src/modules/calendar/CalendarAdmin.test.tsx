import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderAdmin } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { calendarFeed } from '@/test/wireFixtures';
import { holdWrites } from '@/test/holdWrites';
import { calendarModule } from './module';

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
        'GET /modules/{id}/settings': () => ({ settings: { monthView: 'calendar' } }),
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

  it.each([
    { status: 403, sentence: 'This needs a parent.' },
    { status: 422, sentence: 'That person is not in the family.' },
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
});
