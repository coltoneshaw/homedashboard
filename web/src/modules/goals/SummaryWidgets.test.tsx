import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import {
  goal,
  goalAsk,
  goalContainer,
  goalContainerList,
  goalHealthCounts,
  goalList,
  goalRollup,
  goalStreak,
  goalTrack,
} from '@/test/wireFixtures';
import { DatesTile } from './DatesTile';
import { NoteTile } from './NoteTile';
import { StreaksTile } from './StreaksTile';
import { SummaryTile } from './SummaryTile';

const behind = goalTrack({
  trackId: 1,
  health: 'behind',
  healthLabel: 'Behind',
  tone: 'attention',
});
const fine = goalTrack({ trackId: 2, health: 'on_track', healthLabel: 'On track', tone: 'good' });

const goals = [
  goal({
    id: 1,
    title: 'Date night',
    audience: 'people',
    ownerIds: [1],
    dueOn: '2026-12-25',
    daysLeft: 3,
    tracks: [
      {
        ...behind,
        standing: '6 weeks without one',
        streak: goalStreak({ count: 2, best: 8, label: '2 week streak' }),
      },
    ],
  }),
  goal({
    id: 2,
    title: 'Piano',
    audience: 'people',
    ownerIds: [2],
    dueOn: '2027-03-14',
    daysLeft: 82,
    tracks: [
      {
        ...fine,
        ask: goalAsk({ text: 'pedal on the grass' }),
        streak: goalStreak({ count: 12, best: 12, label: '12 day streak' }),
      },
    ],
  }),
];

const list = goalList({
  goals,
  rollup: goalRollup({
    counts: goalHealthCounts({ onTrack: 1, behind: 1, push: 0, over: 0, none: 0 }),
  }),
});

const withGoals = { ...goalsStubs(), 'GET /goals': () => list };

describe('goals.summary', () => {
  it.each([
    ['1x1' as const, ['of 2 on track', '1 need a look']],
    ['2x1' as const, ['of 2 on track', 'Date night', 'Add 8 books by Thu, Dec 31']],
    ['2x2' as const, ['of 2 on track', 'Date night', 'Next: pedal on the grass']],
  ])('at %s says how many are on track and what needs a look', async (size, words) => {
    stubApi(withGoals);
    const { container } = renderUi(<SummaryTile size={size} />);
    await screen.findByText('of 2 on track');
    for (const word of words) expect(container.textContent).toContain(word);
  });

  it('says so when the goals cannot load', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => refuse(500, 'Down') });
    renderUi(<SummaryTile size="1x1" />);
    expect(await screen.findByText('Could not load the goals')).toBeVisible();
  });
});

describe('goals.streaks', () => {
  it('at 1x1 shows the longest streak alone, as a new best, and counts the rest', async () => {
    stubApi(withGoals);
    renderUi(<StreaksTile size="1x1" />);
    expect(await screen.findByText('New best')).toBeVisible();
    expect(screen.getByText('1 more streak going')).toBeVisible();
  });

  it('at 2x1 lists each streak beside its best, longest first', async () => {
    stubApi(withGoals);
    renderUi(<StreaksTile size="2x1" />);
    const rows = await screen.findAllByRole('listitem');
    expect(rows).toHaveLength(2);
    expect(rows[0]).toHaveTextContent('12 day streak');
    expect(rows[1]).toHaveTextContent('best 8');
  });

  it('says so when none is going', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ goals: [] }) });
    renderUi(<StreaksTile size="2x1" />);
    expect(await screen.findByText('No streaks going')).toBeVisible();
  });
});

describe('goals.dates', () => {
  it('at 1x1 shows the soonest date in sleeps and the one after', async () => {
    stubApi(withGoals);
    renderUi(<DatesTile size="1x1" />);
    expect(await screen.findByText('until Date night')).toBeVisible();
    expect(screen.getByText('Piano, in 82 days')).toBeVisible();
  });

  it('at 2x1 adds what is still to do and the dates after', async () => {
    stubApi(withGoals);
    renderUi(<DatesTile size="2x1" />);
    expect(await screen.findByRole('list', { name: 'Coming up' })).toHaveTextContent('82 days');
  });

  it('says so when nothing is coming up', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ goals: [] }) });
    renderUi(<DatesTile size="1x1" />);
    expect(await screen.findByText('Nothing coming up')).toBeVisible();
  });
});

describe('goals.note', () => {
  it.each([
    [{ note: 'Small steps.', noteById: 1, noteOn: '2026-12-14' }, 'Small steps.', 'Alex, Dec 14'],
    [{ note: 'Small steps.' }, 'Small steps.', undefined],
    [{ note: '' }, 'No note yet', undefined],
  ])('draws %j', async (note, words, byline) => {
    const top = goalContainer({ id: 1, name: 'Our year', ...note });
    delete top.parentId;
    stubApi({
      ...goalsStubs(),
      'GET /goal-containers': () => goalContainerList({ containers: [top] }),
    });
    renderUi(<NoteTile />);
    expect(await screen.findByText(words)).toBeVisible();
    if (byline) expect(await screen.findByText(byline)).toBeVisible();
  });
});
