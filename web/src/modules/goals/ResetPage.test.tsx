import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import {
  goal,
  goalAsk,
  goalCan,
  goalEntry,
  goalList,
  goalTrack,
  goalTrackCan,
  goalUnit,
  session,
} from '@/test/wireFixtures';
import { defineModule, defineWidget } from '@/shared/board';
import { goalsModule } from './module';

// Stands in for the chores week, to show which week the page asks it for.
const week = defineModule({
  id: 'chores',
  name: 'Chores',
  widgets: [
    defineWidget({
      id: 'chores.week',
      name: 'Week',
      sizes: ['2x1'],
      parse: (raw): { date?: string } =>
        typeof raw === 'object' && raw !== null && 'date' in raw && typeof raw.date === 'string'
          ? { date: raw.date }
          : {},
      Component: ({ settings }) => <p>week of {settings.date ?? 'today'}</p>,
    }),
  ],
});

const user = userEvent.setup({ delay: null });

const books = goal({
  id: 1,
  title: 'Read twelve books',
  ownerIds: [1, 2],
  tracking: 'shared',
  unit: goalUnit({ kind: 'count', label: 'books', stepMilli: 1000 }),
  tracks: [
    goalTrack({
      trackId: 11,
      standing: '4 of 12 books',
      can: goalTrackCan({ canLog: true, logPersonIds: [1] }),
    }),
  ],
});
const dateNight = goal({
  id: 2,
  title: 'Date night, once a month',
  ownerIds: [1, 2],
  tracking: 'shared',
  tracks: [
    goalTrack({
      trackId: 21,
      standing: '8 weeks since the last one',
      ask: goalAsk({ text: 'Have one by Fri 18 Dec', by: '2026-12-18' }),
      can: goalTrackCan({ canLog: false, logPersonIds: [] }),
    }),
  ],
  can: goalCan({ canLogByHand: false }),
});

function tracked(id: number, ask: string, next: string) {
  return goal({
    id,
    title: `Goal ${String(id)}`,
    tracks: [
      goalTrack({
        trackId: id * 10,
        ask: goalAsk({ by: ask }),
        nextAsk: goalAsk({ by: next }),
        can: goalTrackCan({ canLog: false, logPersonIds: [] }),
      }),
    ],
  });
}

function reset(api: Parameters<typeof renderModule>[1]['api'] = {}) {
  return renderModule(goalsModule, {
    at: '/goals/reset',
    api: { ...goalsStubs(), ...choresStubs(), ...api },
  });
}

describe('ResetPage', () => {
  it('lists the goals the server sends, with where each stands and what the week asks', async () => {
    reset({ 'GET /goals': () => goalList({ goals: [books, dateNight] }) });
    expect(await screen.findByRole('heading', { name: 'Sunday reset' })).toBeVisible();
    expect(await screen.findAllByText('Read twelve books')).not.toHaveLength(0);
    expect(screen.getByText('4 of 12 books')).toBeVisible();
    expect(screen.getByText('8 weeks since the last one')).toBeVisible();
    expect(screen.getByText('Due Fri, Dec 18')).toBeVisible();
  });

  // Today is Mon, Dec 14: the week to come runs to Sun, Dec 20.
  it.each([
    { name: 'yesterday', by: '2026-12-13', words: 'Was due Sun, Dec 13', overdue: true },
    { name: 'a past date', by: '2026-12-11', words: 'Was due Fri, Dec 11', overdue: true },
    { name: 'today', by: '2026-12-14', words: 'Due Mon, Dec 14', overdue: false },
    {
      name: 'the last day of the week',
      by: '2026-12-20',
      words: 'Due Sun, Dec 20',
      overdue: false,
    },
    { name: 'the first day after the week', by: '2026-12-21', words: undefined, overdue: false },
    { name: 'a date far on', by: '2027-02-01', words: undefined, overdue: false },
  ])('$name', async ({ by, words, overdue }) => {
    const late = goal({
      ...dateNight,
      tracks: [
        goalTrack({
          trackId: 21,
          ask: goalAsk({ by }),
          can: goalTrackCan({ canLog: false, logPersonIds: [] }),
        }),
      ],
    });
    reset({ 'GET /goals': () => goalList({ goals: [late] }) });
    await screen.findByRole('heading', { name: 'Sunday reset' });
    if (words) expect(await screen.findByText(words)).toBeVisible();
    else expect(await screen.findByText('Nothing is asked this week')).toBeVisible();
    expect(screen.queryByText('Overdue') !== null).toBe(overdue);
  });

  // Sunday evening and Monday morning, in the household's zone.
  it.each([
    {
      name: 'Sunday 19:00 lists next Monday to Sunday, not what is due today',
      at: '2026-12-21T01:00:00Z',
      due: '2026-12-20',
      words: ['Due Mon, Dec 21', 'Due Sun, Dec 27', 'Overdue', 'Was due Fri, Dec 4'],
      absent: ['Due Sun, Dec 20', 'Due Mon, Dec 28'],
    },
    {
      name: 'Monday 08:00 lists the week that began today',
      at: '2026-12-21T14:00:00Z',
      due: '2026-12-21',
      words: ['Due Mon, Dec 21', 'Due Sun, Dec 27', 'Overdue', 'Was due Fri, Dec 4'],
      absent: ['Due Mon, Dec 28'],
    },
  ])('$name', async ({ at, due, words, absent }) => {
    const goals = [
      tracked(1, due, '2026-12-21'),
      tracked(2, '2026-12-27', '2026-12-27'),
      tracked(3, '2026-12-28', '2026-12-28'),
      tracked(4, '2026-12-04', '2026-12-26'),
    ];
    reset({
      'GET /session': () =>
        session({ kind: 'pin', canAdmin: true, role: 'parent', serverTime: at }),
      'GET /goals': () => goalList({ goals }),
    });
    await screen.findByRole('heading', { name: 'Sunday reset' });
    for (const word of words) expect(await screen.findByText(word)).toBeVisible();
    for (const word of absent) expect(screen.queryByText(word)).toBeNull();
  });

  // How did last week go: the week closing on Sunday, else the one that ended last Sunday.
  it.each([
    {
      name: 'on Sunday evening the week closing today',
      at: '2026-12-21T01:00:00Z',
      says: 'week of today',
    },
    {
      name: 'on Monday the week that ended yesterday',
      at: '2026-12-21T14:00:00Z',
      says: 'week of 2026-12-20',
    },
    {
      name: 'on Wednesday the week that ended on Sunday',
      at: '2026-12-23T14:00:00Z',
      says: 'week of 2026-12-20',
    },
  ])('looks back at $name', async ({ at, says }) => {
    renderModule(goalsModule, {
      at: '/goals/reset',
      beside: [week],
      api: {
        ...goalsStubs(),
        'GET /session': () =>
          session({ kind: 'pin', canAdmin: true, role: 'parent', serverTime: at }),
      },
    });
    expect(await screen.findByText(says)).toBeVisible();
  });

  it('logs a goal for real, once for a double tap', async () => {
    const logged: unknown[] = [];
    reset({
      'GET /goals': () => goalList({ goals: [books] }),
      'POST /goals/{id}/entries': ({ body }) => {
        logged.push(body);
        return goalEntry({ id: 9 });
      },
    });
    const log = await screen.findByRole('button', { name: 'Log' });
    await user.dblClick(log);
    await waitFor(() => {
      expect(logged).toEqual([{ trackId: 11, valueMilli: 1000 }]);
    });
    expect(await screen.findByRole('button', { name: 'Undo' })).toBeVisible();
  });

  it('says the server refused a log, in its words', async () => {
    reset({
      'GET /goals': () => goalList({ goals: [books] }),
      'POST /goals/{id}/entries': () => refuse(403, 'Only Alex may log this'),
    });
    await user.click(await screen.findByRole('button', { name: 'Log' }));
    expect(await screen.findByText('Not logged')).toBeVisible();
    expect(screen.getByText('Only Alex may log this')).toBeVisible();
  });

  it('draws no Log where the reader may not log', async () => {
    reset({ 'GET /goals': () => goalList({ goals: [dateNight] }) });
    expect(await screen.findAllByText('Date night, once a month')).not.toHaveLength(0);
    expect(screen.queryByRole('button', { name: 'Log' })).not.toBeInTheDocument();
  });

  it.each([
    ['no goals', () => goalList({ goals: [] }), 'No goals yet', 'Nothing is asked this week'],
  ])('says so with %s', async (_name, answer, first, second) => {
    reset({ 'GET /goals': answer });
    expect(await screen.findByText(first)).toBeVisible();
    expect(screen.getByText(second)).toBeVisible();
  });

  it('says so when the goals cannot be read', async () => {
    reset({ 'GET /goals': () => refuse(500, 'Down') });
    expect(await screen.findAllByText('Down')).not.toHaveLength(0);
    expect(screen.queryByText('No goals yet')).not.toBeInTheDocument();
  });

  it('opens a person from the list', async () => {
    reset({ 'GET /goals': () => goalList({ goals: [books] }) });
    const label = await screen.findByText('Then each of us:');
    const tile = label.parentElement;
    expect(tile).not.toBeNull();
    if (tile) expect(await within(tile).findAllByRole('button')).not.toHaveLength(0);
  });
});
