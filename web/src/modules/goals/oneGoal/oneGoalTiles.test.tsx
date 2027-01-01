import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactElement } from 'react';
import { beforeEach, describe, expect, it } from 'vitest';
import type { GoalDetail, GoalMark } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import {
  goalAsk,
  goalCan,
  goalContainerReference,
  goalDetail,
  goalEntry,
  goalEntryList,
  goalMark,
  goalPace,
  goalPoint,
  goalRecord,
  goalRunning,
  goalStep,
  goalStreak,
  goalTrack,
  goalTrackCan,
  goalType,
  goalTypeList,
  goalUnit,
  personList,
  session,
  without,
} from '@/test/wireFixtures';
import { holdWrites } from '@/test/holdWrites';
import { eachSeries } from '@/test/goalSeries';
import { AboutTile } from './AboutTile';
import { HistoryTile } from './HistoryTile';
import { PaceTile } from './PaceTile';
import { PeopleTile } from './PeopleTile';
import { parseOneGoal } from './oneGoalSettings';
import { RecordTile } from './RecordTile';
import { StepsTile } from './StepsTile';

const marks: GoalMark[] = [
  goalMark({ from: '2026-11-16', to: '2026-11-22', outcome: 'missed' }),
  goalMark({ from: '2026-11-23', to: '2026-11-29', outcome: 'hit' }),
  goalMark({ from: '2026-11-30', to: '2026-12-06', outcome: 'hit' }),
  goalMark({ from: '2026-12-07', to: '2026-12-13', outcome: 'hit' }),
];

const running = goalRunning({
  from: '2026-12-14',
  to: '2026-12-20',
  doneMilli: 2000,
  ofMilli: 3000,
  isMet: false,
});

/**
A weekly habit with everything a one-goal tile reads.
*/
function habit(overrides: Partial<GoalDetail> = {}): GoalDetail {
  return goalDetail({
    id: 1,
    seriesId: 1,
    title: 'Run three times a week',
    typeKey: 'habit',
    shape: 'total',
    frame: 'repeating',
    rhythm: 'week',
    period: 'week',
    startOn: '2026-01-05',
    unit: goalUnit({ label: 'runs' }),
    tracking: 'shared',
    why: 'Keep my head clear',
    containerPath: [goalContainerReference(), goalContainerReference({ id: 3, name: 'Physical' })],
    tracks: [
      goalTrack({
        trackId: 11,
        health: 'on_track',
        healthLabel: 'On track',
        tone: 'good',
        record: goalRecord({ marks }),
        streak: goalStreak({ count: 3, best: 9, label: '3 week streak' }),
        running,
        pace: goalPace({ text: '3 runs a week, any days', short: '3 a week' }),
        ask: goalAsk({ short: '1 more by Sun', amountMilli: 1000, isTickable: false }),
        lastLabel: 'Today, 7:10',
        series: [
          goalPoint({ on: '2026-01-15', valueMilli: 4000, dueMilli: 3000 }),
          goalPoint({ on: '2026-02-15', valueMilli: 9000, dueMilli: 8000 }),
          goalPoint({ on: '2026-03-15', valueMilli: 20_000, dueMilli: 18_000 }),
          goalPoint({ on: '2026-03-16', valueMilli: 20_000, dueMilli: 18_000 }),
          goalPoint({ on: '2026-03-17', valueMilli: 20_000, dueMilli: 18_000 }),
          goalPoint({ on: '2026-03-18', valueMilli: 20_000, dueMilli: 18_000 }),
        ],
        can: goalTrackCan({ canLog: true }),
      }),
    ],
    ...overrides,
  });
}

const quiet = goalTrackCan({ canLog: false });
const idle = goalRunning({ ...running, doneMilli: 0 });

function serve(goal: GoalDetail, more: Parameters<typeof stubApi>[0] = {}) {
  stubApi({
    ...goalsStubs(),
    'GET /session': () => session(),
    'GET /people': () => personList(),
    ...eachSeries(() => goal),
    'GET /goals/{id}/entries': () =>
      goalEntryList({ entries: [goalEntry({ id: 1, stepId: 1, on: '2026-10-12' })] }),
    'GET /goal-types': () =>
      goalTypeList({
        types: [
          without(
            goalType({
              key: 'habit',
              label: 'Keep a rhythm',
              blurb: '',
              unit: goal.unit,
              frames: [],
              periods: [],
              rhythms: [],
              drawings: [],
            }),
            'direction',
          ),
        ],
      }),
    ...more,
  });
}

const settings = { seriesId: 1 };

describe('the one-goal tiles', () => {
  it.each<[string, (size: never) => ReactElement, string, string]>([
    ['record', (size) => <RecordTile settings={settings} size={size} />, '2x1', 'Missed week 47'],
    ['record', (size) => <RecordTile settings={settings} size={size} />, '2x2', 'This week'],
    ['history', (size) => <HistoryTile settings={settings} size={size} />, '2x1', 'Over the year'],
    ['history', (size) => <HistoryTile settings={settings} size={size} />, '2x2', 'Longest gap'],
    [
      'pace',
      (size) => <PaceTile settings={settings} size={size} />,
      '1x1',
      'by Sunday, 6 days left',
    ],
    ['pace', (size) => <PaceTile settings={settings} size={size} />, '2x1', 'Weeks hit'],
    ['steps', (size) => <StepsTile settings={settings} size={size} />, '1x1', 'Now'],
    ['steps', (size) => <StepsTile settings={settings} size={size} />, '2x2', 'Done Oct 12'],
    ['about', (size) => <AboutTile settings={settings} size={size} />, '1x1', 'Keep a rhythm'],
    ['about', (size) => <AboutTile settings={settings} size={size} />, '2x1', 'Keep my head clear'],
  ])('%s draws what it has to say at %s', async (_name, tile, size, words) => {
    serve(
      habit({
        shape: _name === 'steps' ? 'steps' : 'total',
        steps: [
          goalStep({ id: 1, title: 'Balance bike', isDone: true, sortOrder: 1 }),
          goalStep({ id: 2, title: 'Pedal on the grass', sortOrder: 2 }),
        ],
      }),
    );
    renderUi(tile(size as never));
    expect(await screen.findByText(words, { exact: false })).toBeVisible();
  });

  it('counts the weeks hit and names the ones missed', async () => {
    serve(habit());
    renderUi(<RecordTile settings={settings} size="2x1" />);
    expect(await screen.findByText('of 4 weeks hit')).toBeVisible();
    expect(screen.getByText('3 weeks in a row')).toBeVisible();
    expect(screen.getByText('best 9')).toBeVisible();
    expect(screen.getByText('Missed week 47')).toBeVisible();
  });

  it('says how far ahead of what came due the year is', async () => {
    serve(habit());
    renderUi(<HistoryTile settings={settings} size="2x1" />);
    expect(await screen.findByText('2 ahead of what came due')).toBeVisible();
  });

  it('logs a run from the pace tile and refuses nothing it may not do', async () => {
    const posted: unknown[] = [];
    serve(habit(), {
      'POST /goals/{id}/entries': ({ body }) => {
        posted.push(body);
        return goalEntry();
      },
    });
    renderUi(<PaceTile settings={settings} size="1x1" />);
    await userEvent.click(await screen.findByRole('button', { name: 'Log' }));
    await waitFor(() => {
      expect(posted).toEqual([{ trackId: 11, valueMilli: 1000 }]);
    });
  });

  it('names the person a parent logs for on a number only one may log', async () => {
    const posted: unknown[] = [];
    const shared = goalTrack({ trackId: 11, running, can: goalTrackCan({ logPersonIds: [3] }) });
    delete shared.personId;
    serve(habit({ tracks: [shared] }), {
      'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
      'POST /goals/{id}/entries': ({ body }) => {
        posted.push(body);
        return goalEntry();
      },
    });
    renderUi(<PaceTile settings={settings} size="1x1" />);
    await userEvent.click(await screen.findByRole('button', { name: 'Log' }));
    await waitFor(() => {
      expect(posted).toEqual([{ trackId: 11, valueMilli: 1000, personId: 3 }]);
    });
  });

  it('has no log button for a goal that takes no hand entry', async () => {
    serve(
      habit({
        can: goalCan({ canLogByHand: false }),
        tracks: [goalTrack({ trackId: 11, running, can: quiet })],
      }),
    );
    renderUi(<PaceTile settings={settings} size="1x1" />);
    expect(await screen.findByText('run to go')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Log' })).not.toBeInTheDocument();
  });

  it('ticks the step to do now', async () => {
    const ticked: unknown[] = [];
    serve(
      habit({
        shape: 'steps',
        steps: [
          goalStep({ id: 1, title: 'Balance bike', isDone: true, sortOrder: 1 }),
          goalStep({ id: 2, title: 'Pedal on the grass', sortOrder: 2 }),
          goalStep({ id: 3, title: 'Start off alone', sortOrder: 3 }),
        ],
      }),
      {
        'PUT /goals/{id}/steps/{stepId}': ({ path, body }) => {
          ticked.push([path['stepId'], body]);
          return habit();
        },
      },
    );
    renderUi(<StepsTile settings={settings} size="1x1" />);
    expect(await screen.findByText('Pedal on the grass')).toBeVisible();
    expect(screen.getByText('Then: start off alone')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Tick' }));
    await waitFor(() => {
      expect(ticked).toEqual([['2', { isDone: true }]]);
    });
  });

  it('shows each person of a goal counted for each, and who is behind', async () => {
    serve(
      habit({
        tracking: 'each',
        tracks: [
          goalTrack({
            trackId: 11,
            personId: 1,
            health: 'on_track',
            healthLabel: 'On track',
            running,
          }),
          goalTrack({
            trackId: 12,
            personId: 2,
            health: 'behind',
            healthLabel: 'Behind',
            running: idle,
          }),
        ],
      }),
    );
    renderUi(<PeopleTile settings={settings} size="1x1" />);
    expect(await screen.findByText('of 2 on track')).toBeVisible();
    expect(screen.getByText('Jo, 3 runs to go by Sunday')).toBeVisible();
  });

  it('lists a row for each person at the wider size', async () => {
    serve(
      habit({
        tracks: [
          goalTrack({
            trackId: 11,
            personId: 1,
            health: 'on_track',
            healthLabel: 'On track',
            running,
          }),
          goalTrack({ trackId: 12, personId: 2, health: 'behind', running }),
        ],
      }),
    );
    renderUi(<PeopleTile settings={settings} size="2x1" />);
    const list = await screen.findByRole('list', { name: 'People' });
    expect(within(list).getByText('Alex')).toBeVisible();
    expect(within(list).getAllByText('Behind')).toHaveLength(1);
  });

  it.each([
    ['record', <RecordTile key="a" settings={settings} size="2x1" />],
    ['history', <HistoryTile key="b" settings={settings} size="2x1" />],
    ['pace', <PaceTile key="c" settings={settings} size="1x1" />],
    ['steps', <StepsTile key="d" settings={settings} size="1x1" />],
    ['about', <AboutTile key="e" settings={settings} size="1x1" />],
  ])('%s says so when the goal cannot be read', async (_name, tile) => {
    stubApi({ ...goalsStubs(), ...eachSeries(() => refuse(500, 'Down')) });
    renderUi(tile);
    expect(await screen.findByText('Could not load')).toBeVisible();
  });

  it.each([
    [{ seriesId: 7 }, 7],
    [{ seriesId: 0 }, 0],
    [{ seriesId: '7' }, 0],
    [{ seriesId: 1.5 }, 0],
    [null, 0],
    [undefined, 0],
  ])('reads settings %j as series %s', (raw, id) => {
    expect(parseOneGoal(raw)).toEqual({ seriesId: id });
  });

  it.each([
    {
      place: 'the Log button of the pace tile',
      goal: () => habit(),
      tile: <PaceTile settings={settings} size="1x1" />,
      button: 'Log',
      route: 'POST /goals/{id}/entries',
    },
    {
      place: 'the Tick button of the steps tile',
      goal: () =>
        habit({
          shape: 'steps',
          steps: [
            goalStep({ id: 2, title: 'Pedal on the grass', sortOrder: 2 }),
            goalStep({ id: 3, title: 'Start off alone', sortOrder: 3 }),
          ],
        }),
      tile: <StepsTile settings={settings} size="1x1" />,
      button: 'Tick',
      route: 'PUT /goals/{id}/steps/{stepId}',
    },
  ] as const)(
    'two quick taps on $place send one request',
    async ({ goal, tile, button, route }) => {
      let sent = 0;
      serve(goal(), {
        [route]: () => {
          sent += 1;
          return route.startsWith('PUT') ? habit() : goalEntry();
        },
      });
      const { release } = holdWrites();
      renderUi(tile);
      const tap = await screen.findByRole('button', { name: button });
      await userEvent.click(tap);
      await userEvent.click(tap);
      release();
      await waitFor(() => {
        expect(sent).toBe(1);
      });
    },
  );
});

async function tap() {
  await userEvent.click(await screen.findByRole('button', { name: 'Log' }));
}

describe('the pace tile at the bare wall', () => {
  const logged: unknown[] = [];
  beforeEach(() => {
    logged.length = 0;
  });

  // Backing out partway leaves nothing behind: on the goal's own page the
  // hook stays, and a signed-in person's Log asks the amount afresh.
  it.each([
    {
      name: 'Who is it? closed after the amount',
      backOut: async () => {
        const field = await screen.findByLabelText(/Amount, mi/);
        await userEvent.clear(field);
        await userEvent.type(field, '5');
        const dialogs = await screen.findAllByRole('dialog');
        const dialog = dialogs.at(-1) ?? document.body;
        await userEvent.click(within(dialog).getByRole('button', { name: 'Log' }));
        await screen.findByRole('dialog', { name: 'Who is it?' });
        await userEvent.keyboard('{Escape}');
      },
    },
    {
      name: 'the amount cancelled',
      backOut: async () => {
        await screen.findByLabelText(/Amount, mi/);
        const dialogs = await screen.findAllByRole('dialog');
        const dialog = dialogs.at(-1) ?? document.body;
        await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
      },
    },
  ])('asks the amount again after $name', async ({ backOut }) => {
    const state: { personId?: number } = {};
    const track = () => {
      const each = goalTrack({
        trackId: 11,
        running,
        can: goalTrackCan({ canLog: state.personId !== undefined, logPersonIds: [1, 3] }),
      });
      delete each.personId;
      return each;
    };
    const current = () =>
      habit({
        shape: 'total',
        unit: goalUnit({ kind: 'distance', label: 'mi', stepMilli: 1000 }),
        tracks: [track()],
      });
    serve(habit(), {
      ...eachSeries(() => current()),
      'POST /goals/{id}/entries': ({ body }) => {
        logged.push(body);
        return goalEntry();
      },
      'GET /session': () =>
        session({
          kind: 'device',
          canAdmin: false,
          ...(state.personId !== undefined && {
            personId: state.personId,
            role: 'parent' as const,
          }),
        }),
    });
    const { client } = renderUi(<PaceTile settings={settings} size="1x1" />);
    await tap();
    await backOut();
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: /^Log |Who is it/ })).not.toBeInTheDocument();
    });
    // Alex, a parent, signs in at the wall and logs for Fi.
    state.personId = 1;
    await client.invalidateQueries();
    await waitFor(() => {
      expect(client.isFetching()).toBe(0);
    });
    await tap();
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.click(within(question).getByText('Fi'));
    const field = await screen.findByLabelText(/Amount, mi/);
    await userEvent.clear(field);
    await userEvent.type(field, '7');
    const dialogs = await screen.findAllByRole('dialog');
    const dialog = dialogs.at(-1) ?? document.body;
    await userEvent.click(within(dialog).getByRole('button', { name: 'Log' }));
    await waitFor(() => {
      expect(logged).toEqual([{ trackId: 11, valueMilli: 7000, personId: 3 }]);
    });
    expect(screen.queryByRole('dialog', { name: 'Who is it?' })).not.toBeInTheDocument();
  });
});
