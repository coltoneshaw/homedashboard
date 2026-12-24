import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ChoreTripInput } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { choreJob, choreJobs, choreTrip, choreTripJob, choreTrips } from '@/test/wireFixtures';
import { choresModule } from '../module';

interface Sent {
  added: ChoreTripInput[];
  changed: { id: string; trip: ChoreTripInput }[];
  removed: string[];
}

function server(extra: Stubs = {}) {
  const sent: Sent = { added: [], changed: [], removed: [] };
  const api: Stubs = {
    'GET /chores/trips': () =>
      choreTrips({
        trips: [
          choreTrip({
            id: 1,
            personId: 1,
            title: 'Denver',
            firstDay: '2026-12-28',
            lastDay: '2026-12-31',
            jobs: [choreTripJob({ jobId: 10, standInId: 2 }), { jobId: 11 }],
          }),
          choreTrip({
            id: 2,
            personId: 3,
            title: 'Camp',
            firstDay: '2026-10-14',
            lastDay: '2026-10-16',
            jobs: [],
          }),
        ],
      }),
    'GET /chores/jobs': () =>
      choreJobs({
        jobs: [
          choreJob({ id: 10, title: 'Bins out', personId: 1 }),
          choreJob({ id: 11, title: 'Vacuum', personId: 1 }),
          choreJob({ id: 12, title: 'Feed the cat', personId: 3 }),
        ],
      }),
    'POST /chores/trips': ({ body }) => {
      sent.added.push(body);
      return choreTrip({ ...body, id: 9 });
    },
    'PUT /chores/trips/{id}': ({ path, body }) => {
      sent.changed.push({ id: path['id'] ?? '', trip: body });
      return choreTrip({ ...body, id: 1 });
    },
    'DELETE /chores/trips/{id}': ({ path }) => {
      sent.removed.push(path['id'] ?? '');
    },
    ...extra,
  };
  return { api, sent };
}

describe('TravelPage', () => {
  it('lists trips coming up and the last ones, with what they do to jobs', async () => {
    renderModule(choresModule, { at: '/chores/travel', api: server().api });
    const coming = await screen.findByRole('list', { name: 'Trips coming up' });
    expect(within(coming).getByText('Alex, Denver')).toBeVisible();
    expect(within(coming).getByText(/1 handed over, 1 excused/)).toBeVisible();
    expect(within(coming).getByText('In 14 days')).toBeVisible();
    const last = screen.getByRole('list', { name: 'Last trips' });
    expect(within(last).getByText('Fi, Camp')).toBeVisible();
    const days = screen.getByRole('list', { name: 'Days away this year' });
    expect(within(days).getByText('4 days')).toBeVisible();
    expect(within(days).getByText('3 days')).toBeVisible();
  });

  it('says so when the trips cannot be loaded', async () => {
    renderModule(choresModule, {
      at: '/chores/travel',
      api: { ...server().api, 'GET /chores/trips': () => refuse(500, 'Trips are down.') },
    });
    expect(await screen.findByText('Could not load the trips')).toBeVisible();
  });

  it("adds a trip: each of the traveler's jobs is handed over or excused", async () => {
    const { api, sent } = server();
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a trip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a trip' });
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'Who is away' }),
      'Alex',
    );
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Where' }), 'Denver');
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Bins out' }), 'Jo');
    expect(within(dialog).getByRole('combobox', { name: 'Vacuum' })).toHaveDisplayValue('Excuse');
    expect(within(dialog).queryByText('Feed the cat')).toBeNull();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save trip' }));
    await waitFor(() => {
      expect(sent.added).toEqual([
        {
          personId: 1,
          title: 'Denver',
          firstDay: '2026-12-14',
          lastDay: '2026-12-14',
          jobs: [{ jobId: 10, standInId: 2 }, { jobId: 11 }],
        },
      ]);
    });
  });

  it('keeps the dialog open and says the sentence when the server refuses', async () => {
    const { api } = server({
      'POST /chores/trips': () => refuse(409, 'They already have a trip in those days.'),
    });
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a trip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a trip' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save trip' }));
    expect(await screen.findByText('They already have a trip in those days.')).toBeVisible();
    expect(screen.getByRole('dialog', { name: 'Add a trip' })).toBeVisible();
  });

  it('changes a trip with its answers filled in', async () => {
    const { api, sent } = server();
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Change Alex, Denver' }));
    const dialog = await screen.findByRole('dialog', { name: 'Change trip' });
    expect(within(dialog).getByRole('combobox', { name: 'Bins out' })).toHaveDisplayValue('Jo');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save trip' }));
    await waitFor(() => {
      expect(sent.changed).toEqual([
        {
          id: '1',
          trip: {
            personId: 1,
            title: 'Denver',
            firstDay: '2026-12-28',
            lastDay: '2026-12-31',
            jobs: [{ jobId: 10, standInId: 2 }, { jobId: 11 }],
          },
        },
      ]);
    });
  });

  it('removes a trip after asking', async () => {
    const { api, sent } = server();
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Alex, Denver' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(sent.removed).toEqual(['1']);
    });
  });
});
