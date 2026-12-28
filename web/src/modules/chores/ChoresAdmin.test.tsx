import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ChoreJobInput, ChoreJobOrder, Repeat } from '@/lib/wire';
import { holdWrites } from '@/test/holdWrites';
import { refuse, renderAdmin } from '@/test/renderUi';
import type { Stubs } from '@/test/stubApi';
import {
  choreJob,
  choreJobs,
  choreTick,
  choreTickResult,
  choreTicks,
  repeat,
  starRules,
} from '@/test/wireFixtures';
import { choresModule } from './module';

interface Sent {
  added: ChoreJobInput[];
  changed: { id: string; job: ChoreJobInput }[];
  ordered: ChoreJobOrder[];
  removed: string[];
  undone: string[];
}

function serverWith(extra: Stubs = {}) {
  const sent: Sent = { added: [], changed: [], ordered: [], removed: [], undone: [] };
  const api: Stubs = {
    'GET /chores/jobs': () =>
      choreJobs({
        jobs: [
          choreJob({ id: 10, title: 'Feed the cat', cadence: 'daily', personId: 2, sortOrder: 1 }),
          choreJob({
            id: 11,
            title: 'Take out the bins',
            cadence: 'weekly',
            repeat: repeat({ interval: 2, weekdays: 2 }),
            startsOn: '2026-12-15',
            repeatLabel: 'Every 2 weeks on Tuesday',
            stars: 2,
            dueWeekday: 2,
            dayPart: 'evening',
            sortOrder: 2,
          }),
        ],
      }),
    'GET /chores/ticks': () =>
      choreTicks({ ticks: [choreTick({ id: 5, title: 'Feed the cat', personId: 2, stars: 1 })] }),
    'GET /stars/rules': () => starRules({ starsPerWeeklyJob: 3 }),
    'POST /chores/jobs': ({ body }) => {
      sent.added.push(body);
      return choreJob({ id: 12 });
    },
    'PUT /chores/jobs/order': ({ body }) => {
      sent.ordered.push(body);
      return choreJobs();
    },
    'PUT /chores/jobs/{id}': ({ path, body }) => {
      sent.changed.push({ id: path['id'] ?? '', job: body });
      return choreJob();
    },
    'DELETE /chores/jobs/{id}': ({ path }) => {
      sent.removed.push(path['id'] ?? '');
    },
    'DELETE /chores/ticks/{id}': ({ path }) => {
      sent.undone.push(path['id'] ?? '');
      return choreTickResult({ starsAdded: -1 });
    },
    ...extra,
  };
  return { api, sent };
}

/**
A rule with no weekdays: the fixture's own names one.
*/
function anyDay(every: Repeat['every']): Repeat {
  const rule = repeat({ every });
  delete rule.weekdays;
  return rule;
}

async function openBins() {
  await userEvent.click(await screen.findByRole('button', { name: 'Edit Take out the bins' }));
  return screen.findByRole('dialog', { name: 'Edit Take out the bins' });
}

describe('ChoresAdmin', () => {
  it('lists the jobs as the server keeps them, and what was done', async () => {
    renderAdmin(choresModule, 'chores', { api: serverWith().api });
    expect(
      await screen.findByRole('row', { name: /Feed the cat.*Every day.*Morning.*1/ }),
    ).toBeVisible();
    expect(
      screen.getByRole('row', {
        name: /Take out the bins.*Up for grabs.*Every 2 weeks on Tuesday.*Evening.*2/,
      }),
    ).toBeVisible();
    expect(screen.getByRole('button', { name: 'Undo Feed the cat' })).toBeVisible();
  });

  it('says so when the jobs cannot be loaded', async () => {
    const { api } = serverWith({ 'GET /chores/jobs': () => refuse(500, 'The jobs are down.') });
    renderAdmin(choresModule, 'chores', { api });
    expect(await screen.findByText('Could not load the jobs')).toBeVisible();
  });

  it('adds a job, starting at the weekly stars from the rules', async () => {
    const { api, sent } = serverWith();
    renderAdmin(choresModule, 'chores', { api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add job' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add job' });
    expect(within(dialog).getByRole('textbox', { name: 'Stars' })).toHaveValue('3');
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Job' }), 'Wash the car');
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Who' }), 'Jo');
    await userEvent.selectOptions(
      within(dialog).getByRole('combobox', { name: 'When' }),
      'Evening',
    );
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent.added).toEqual([
        {
          title: 'Wash the car',
          stars: 3,
          dayPart: 'evening',
          personId: 2,
          repeat: anyDay('week'),
          startsOn: '2026-12-14',
        },
      ]);
    });
  });

  it.each<[string, Partial<ChoreJobInput>]>([
    [
      'Every day',
      {
        repeat: anyDay('day'),
        startsOn: '2026-12-15',
        personId: 3,
      },
    ],
    ['Every week (any day)', { repeat: anyDay('week'), startsOn: '2026-12-15', personId: 3 }],
  ])('changes a job to %s and sends it whole', async (choice, when) => {
    const { api, sent } = serverWith();
    renderAdmin(choresModule, 'chores', { api });
    const dialog = await openBins();
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Who' }), 'Fi');
    await userEvent.click(within(dialog).getByRole('combobox', { name: 'How often' }));
    await userEvent.click(await screen.findByRole('option', { name: choice, hidden: true }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent.changed).toEqual([
        {
          id: '11',
          job: { title: 'Take out the bins', stars: 2, dayPart: 'evening', ...when },
        },
      ]);
    });
  });

  it('makes a job a one-off on its start day, up for grabs', async () => {
    const { api, sent } = serverWith();
    renderAdmin(choresModule, 'chores', { api });
    const dialog = await openBins();
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Who' }), 'Fi');
    await userEvent.click(within(dialog).getByRole('combobox', { name: 'How often' }));
    await userEvent.click(
      await screen.findByRole('option', { name: 'Does not repeat', hidden: true }),
    );
    expect(within(dialog).queryByRole('combobox', { name: 'Who' })).toBeNull();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent.changed).toEqual([
        {
          id: '11',
          job: { title: 'Take out the bins', stars: 2, dayPart: 'evening', dueOn: '2026-12-15' },
        },
      ]);
    });
  });

  it('keeps the form open and shows the sentence when the server says no', async () => {
    const { api } = serverWith({
      'PUT /chores/jobs/{id}': () => refuse(422, 'A job that ends must start first.'),
    });
    renderAdmin(choresModule, 'chores', { api });
    const dialog = await openBins();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('A job that ends must start first.')).toBeVisible();
  });

  it.each([
    { move: 'Move Feed the cat down', ids: [11, 10] },
    { move: 'Move Take out the bins up', ids: [11, 10] },
  ])('puts the jobs in order: $move', async ({ move, ids }) => {
    const { api, sent } = serverWith();
    renderAdmin(choresModule, 'chores', { api });
    await userEvent.click(await screen.findByRole('button', { name: move }));
    await waitFor(() => {
      expect(sent.ordered).toEqual([{ ids }]);
    });
  });

  it('cannot move the first job up or the last one down', async () => {
    renderAdmin(choresModule, 'chores', { api: serverWith().api });
    expect(await screen.findByRole('button', { name: 'Move Feed the cat up' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Move Take out the bins down' })).toBeDisabled();
  });

  it('removes a job after asking', async () => {
    const { api, sent } = serverWith();
    renderAdmin(choresModule, 'chores', { api });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Feed the cat' }));
    const confirm = await screen.findByRole('dialog', { name: 'Remove Feed the cat?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(sent.removed).toEqual(['10']);
    });
  });

  it('says why a job was not removed, in the question, and removes on a second try', async () => {
    let isRefused = true;
    const { api, sent } = serverWith({
      'DELETE /chores/jobs/{id}': ({ path }) => {
        if (isRefused) return refuse(409, 'Someone has this one on their list today.');
        sent.removed.push(path['id'] ?? '');
        return undefined;
      },
    });
    renderAdmin(choresModule, 'chores', { api });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Feed the cat' }));
    const question = await screen.findByRole('dialog', { name: 'Remove Feed the cat?' });
    await userEvent.click(within(question).getByRole('button', { name: 'Remove' }));
    expect(
      await within(question).findByText('Someone has this one on their list today.'),
    ).toBeVisible();
    expect(sent.removed).toEqual([]);
    isRefused = false;
    await userEvent.click(within(question).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(sent.removed).toEqual(['10']);
    });
  });

  it('undoes a done job once, however many times it is tapped', async () => {
    const { api, sent } = serverWith();
    renderAdmin(choresModule, 'chores', { api });
    const undo = await screen.findByRole('button', { name: 'Undo Feed the cat' });
    const held = holdWrites();
    await userEvent.dblClick(undo);
    held.release();
    await waitFor(() => {
      expect(sent.undone).toEqual(['5']);
    });
  });

  it.each([
    {
      route: 'POST /chores/jobs' as const,
      start: async () => {
        await userEvent.click(await screen.findByRole('button', { name: 'Add job' }));
        const dialog = await screen.findByRole('dialog', { name: 'Add job' });
        await userEvent.type(within(dialog).getByRole('textbox', { name: 'Job' }), 'Wash the car');
        await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
      },
    },
    {
      route: 'DELETE /chores/ticks/{id}' as const,
      start: async () => {
        await userEvent.click(await screen.findByRole('button', { name: 'Undo Feed the cat' }));
      },
    },
  ])('says what the server refused for $route', async ({ route, start }) => {
    const { api } = serverWith({ [route]: () => refuse(403, 'Only a parent can do that.') });
    renderAdmin(choresModule, 'chores', { api });
    await start();
    expect(await screen.findByText('Only a parent can do that.')).toBeVisible();
  });
});
