import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderAdmin } from '@/test/renderModule';
import { calendarFeed } from '@/test/wireFixtures';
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
    expect(family).toHaveTextContent('Colton');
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
});
