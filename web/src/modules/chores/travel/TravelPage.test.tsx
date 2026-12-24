import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ChoreTripInput } from '@/lib/wire';
import { choresStubs } from '@/test/choresHousehold';
import { holdWrites } from '@/test/holdWrites';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import {
  choreJob,
  choreJobs,
  choreTrip,
  choreTripJob,
  choreTrips,
  moduleList,
} from '@/test/wireFixtures';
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

  it('starts with nobody chosen and asks before it saves', async () => {
    const { api, sent } = server();
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a trip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a trip' });
    expect(within(dialog).getByRole('combobox', { name: 'Who is away' })).toHaveDisplayValue(
      'Choose',
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save trip' }));
    expect(await within(dialog).findByText('Choose who is away.')).toBeVisible();
    expect(sent.added).toEqual([]);
  });

  it('can add a trip for everyone, which names no jobs', async () => {
    const { api, sent } = server();
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a trip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a trip' });
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'Who is away' }),
      'Everyone',
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save trip' }));
    await waitFor(() => {
      expect(sent.added).toEqual([{ firstDay: '2026-12-14', lastDay: '2026-12-14', jobs: [] }]);
    });
  });

  it.each([
    [400, 'The trip cannot end before it starts.'],
    [409, 'They already have a trip in those days.'],
    [404, 'That person is gone.'],
  ])('a %i keeps the dialog open and says the sentence', async (status, sentence) => {
    const { api } = server({ 'POST /chores/trips': () => refuse(status, sentence) });
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a trip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a trip' });
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'Who is away' }),
      'Alex',
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save trip' }));
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByRole('dialog', { name: 'Add a trip' })).toBeVisible();
  });

  it('sends one trip when Save is pressed twice', async () => {
    const { api, sent } = server();
    renderModule(choresModule, { at: '/chores/travel', api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a trip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a trip' });
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'Who is away' }),
      'Alex',
    );
    const held = holdWrites();
    await userEvent.dblClick(within(dialog).getByRole('button', { name: 'Save trip' }));
    held.release();
    await waitFor(() => {
      expect(sent.added).toHaveLength(1);
    });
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

function modulesSaid(pages: string[]): Stubs {
  return {
    'GET /modules': () =>
      moduleList({
        modules: [
          {
            id: 'chores',
            name: 'Chores',
            about: 'Jobs, stars and what is up for grabs.',
            isEnabled: true,
            isCore: false,
            pages,
          },
        ],
      }),
  };
}

describe('the way to Travel from Chores', () => {
  it('is a link for a parent the server gave the page to, and no Travel tile', async () => {
    const asked: string[] = [];
    renderModule(choresModule, {
      at: '/chores',
      api: {
        ...choresStubs(),
        ...modulesSaid(['/chores', '/chores/travel']),
        'GET /chores/trips': () => {
          asked.push('trips');
          return choreTrips();
        },
      },
    });
    expect(await screen.findByRole('link', { name: 'Travel' })).toHaveAttribute(
      'href',
      '/chores/travel',
    );
    expect(asked).toEqual([]);
  });

  it.each([
    ['a kid', { who: 'kid', personId: 3 }],
    ['the bare wall', { who: 'wall' }],
  ] as const)('%s gets no link, no tile and never asks for trips', async (_name, reader) => {
    const asked: string[] = [];
    renderModule(choresModule, {
      at: '/chores',
      ...reader,
      api: {
        ...choresStubs(),
        ...modulesSaid(['/chores']),
        'GET /chores/trips': () => {
          asked.push('trips');
          return refuse(403, 'Only a parent may read trips.');
        },
      },
    });
    expect(await screen.findByRole('heading', { name: 'Jo' })).toBeVisible();
    expect(screen.queryByRole('link', { name: 'Travel' })).toBeNull();
    expect(screen.queryByText('Could not load the trips')).toBeNull();
    expect(asked).toEqual([]);
  });

  it.each([
    ['a kid', { who: 'kid', personId: 3 }],
    ['the bare wall', { who: 'wall' }],
  ] as const)(
    '%s who is not given the page draws no strip and asks for no week',
    async (_name, reader) => {
      const asked: string[] = [];
      renderModule(choresModule, {
        at: '/chores/travel',
        ...reader,
        api: {
          ...choresStubs(),
          ...modulesSaid(['/chores']),
          'GET /chores/trips/week': () => {
            asked.push('week');
            return refuse(403, 'Only a parent may read trips.');
          },
        },
      });
      // The registry has no route for them, so nothing of the page is drawn and nothing is asked.
      await waitFor(() => {
        expect(screen.queryByRole('heading', { name: 'Travel' })).toBeNull();
      });
      expect(screen.queryByText('Week by week')).toBeNull();
      expect(screen.queryByText('Could not load the week')).toBeNull();
      expect(asked).toEqual([]);
    },
  );
});
