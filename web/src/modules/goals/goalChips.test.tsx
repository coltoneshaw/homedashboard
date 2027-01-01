import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { GoalTrack } from '@/lib/wire';
import { choresStubs } from '@/test/choresHousehold';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderAdmin, renderModule } from '@/test/renderModule';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  goal,
  goalAsk,
  goalDetail,
  goalList,
  goalPace,
  goalTrack,
  goalTrackDropped,
  goalTrackNotReached,
  goalTrackPutAway,
  goalTrackReached,
} from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
import { AllGoalsTile } from './lists/AllGoalsTile';
import { GoalSheetView } from './GoalSheetView';
import { GoalTile } from './GoalTile';
import { goalsModule } from './module';

/**
What the server sends for a goal in each state: the chip's words and tone, and
for a goal that is closed or put away, no pace, no running line and no ask.
*/
const states: {
  name: string;
  track: GoalTrack;
  chip: string | undefined;
  look: string;
  /**
  A tile says its word only when the goal asks for something (a push, behind,
  paused); its sheet always does.
  */
  isQuietOnTile?: boolean;
}[] = [
  {
    name: 'open and on track',
    track: goalTrack({ healthLabel: 'On track', tone: 'calm', health: 'on_track' }),
    chip: 'On track',
    look: 'default',
    isQuietOnTile: true,
  },
  {
    name: 'paused while its screen is off',
    track: goalTrack({ healthLabel: 'Paused', tone: 'quiet', health: 'none' }),
    chip: 'Paused',
    look: 'default',
  },
  {
    name: 'open and behind',
    track: goalTrack({ healthLabel: 'Behind', tone: 'alert', health: 'behind' }),
    chip: 'Behind',
    look: 'red',
  },
  {
    name: 'open and needing a push',
    track: goalTrack({ healthLabel: 'Needs a push', tone: 'attention', health: 'push' }),
    chip: 'Needs a push',
    look: 'coral',
  },
  {
    name: 'closed as reached',
    track: goalTrackReached(),
    chip: 'Reached',
    look: 'green',
    isQuietOnTile: true,
  },
  {
    name: 'closed as not reached',
    track: goalTrackNotReached(),
    chip: 'Not reached',
    look: 'default',
    isQuietOnTile: true,
  },
  {
    name: 'put away',
    track: goalTrackPutAway(),
    chip: 'Put away',
    look: 'default',
    isQuietOnTile: true,
  },
  { name: 'dropped, with no chip', track: goalTrackDropped(), chip: undefined, look: 'default' },
  {
    name: 'the words Behind with a good tone',
    track: goalTrack({ healthLabel: 'Behind', tone: 'good', health: 'behind' }),
    chip: 'Behind',
    look: 'green',
  },
  {
    name: 'a tone this screen does not know',
    track: goalTrack({ healthLabel: 'Special', tone: 'sparkly' as GoalTrack['tone'] }),
    chip: 'Special',
    look: 'default',
  },
];

const stoppedStates = states.filter((each) => each.track.pace === undefined);
const chipWords = /Reached|Not reached|Put away|Behind|On track|Needs a push|Paused|Special/;

function serve(track: GoalTrack) {
  stubApi({
    ...goalsStubs(),
    ...eachSeries(() => goalDetail({ ...goal(), tracks: [track] })),
  });
}

function expectClean() {
  expect(document.body).not.toHaveTextContent('undefined');
  expect(document.body).not.toHaveTextContent('null');
}

describe('the chip on a goal, from what the server sends', () => {
  it.each(states)('a tile for a goal $name', async ({ track, chip, isQuietOnTile }) => {
    serve(track);
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    await screen.findByRole('heading', { name: 'Read twelve books' });
    if (chip === undefined || isQuietOnTile)
      expect(screen.queryByText(chipWords)).not.toBeInTheDocument();
    else expect(await screen.findByText(chip)).toBeVisible();
    expectClean();
  });

  it.each(states)('the sheet for a goal $name', async ({ track, chip }) => {
    serve(track);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await screen.findByText('Where it stands');
    if (chip === undefined) expect(screen.queryByText(chipWords)).not.toBeInTheDocument();
    else expect(await screen.findByText(chip)).toBeVisible();
    expectClean();
  });

  it.each(stoppedStates)(
    'a tile and the sheet for a goal $name carry no pace, ask or running line',
    async ({ track }) => {
      serve(track);
      const { unmount } = renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x2" />);
      await screen.findByRole('heading', { name: 'Read twelve books' });
      expect(screen.queryByText(goalAsk().short)).not.toBeInTheDocument();
      expect(screen.queryByText(goalPace().text)).not.toBeInTheDocument();
      unmount();
      renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
      await screen.findByText('Where it stands');
      expect(screen.queryByText(goalAsk().text)).not.toBeInTheDocument();
      expect(screen.queryByText(goalPace().text)).not.toBeInTheDocument();
    },
  );

  it.each(states.filter((each) => each.chip !== undefined && !each.isQuietOnTile))(
    'draws the $chip chip by its tone, not its words',
    async ({ track, chip = '', look }) => {
      serve(track);
      renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
      const found = await screen.findByText(chip);
      const badge = found.closest('.mantine-Badge-root');
      expect(badge).not.toBeNull();
      const style = badge?.getAttribute('style') ?? '';
      if (look === 'default') expect(style).not.toMatch(/red|coral|green/);
      else expect(style).toContain(`--mantine-color-${look}-`);
    },
  );
});

const closed = (track: GoalTrack) =>
  goal({
    id: 31,
    seriesId: 31,
    title: 'Camp out',
    state: 'closed',
    outcome: 'reached',
    ownerIds: [1],
    tracks: [track],
  });

/**
The other places a goal's chip is drawn, through the module as it is mounted.
A closed goal on each of them: the chip in the server's words, or none.
*/
describe('a closed goal on the other screens', () => {
  const stopped = states.filter((each) => each.track.pace === undefined);
  it.each(stopped)('Sunday reset for a goal $name', async ({ track, chip }) => {
    renderModule(goalsModule, {
      at: '/goals/reset',
      api: {
        ...goalsStubs(),
        ...choresStubs(),
        'GET /goals': () => goalList({ goals: [closed(track)] }),
      },
    });
    await screen.findByRole('heading', { name: 'Sunday reset' });
    if (chip === undefined) expect(screen.queryByText(chipWords)).not.toBeInTheDocument();
    else expect(await screen.findByText(chip)).toBeVisible();
    expectClean();
  });

  it.each(stopped)('the person page for a goal $name', async ({ track }) => {
    renderModule(goalsModule, {
      at: '/goals/1',
      api: { ...goalsStubs(), 'GET /goals': () => goalList({ goals: [closed(track)] }) },
    });
    // A person's page draws what is running; a closed goal may or may not be on it, and never breaks it.
    await screen.findByRole('heading', { name: /goals/i });
    expectClean();
  });

  it.each(stopped)('Our year for a goal $name', async ({ track }) => {
    renderModule(goalsModule, {
      at: '/goals/year',
      api: { ...goalsStubs(), 'GET /goals': () => goalList({ goals: [closed(track)] }) },
    });
    await screen.findByText('Keep moving');
    expectClean();
  });

  it.each(stopped)('the Our goals list for a goal $name', async ({ track, chip }) => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ goals: [closed(track)] }) });
    renderUi(<AllGoalsTile settings={{ module: '' }} size="2x2" />);
    await screen.findByText('Camp out');
    if (chip === undefined) expect(screen.queryByText(chipWords)).not.toBeInTheDocument();
    else expect(await screen.findByText(chip)).toBeVisible();
    expectClean();
  });

  it.each(stopped)('Admin Goals for a goal $name', async ({ track }) => {
    renderAdmin(goalsModule, 'goals', {
      api: {
        ...goalsStubs(),
        'GET /goals': ({ query }) =>
          goalList({ goals: query.get('state') === 'closed' ? [closed(track)] : [] }),
      },
    });
    expect(await screen.findByRole('row', { name: /Camp out/ })).toHaveTextContent('Closed');
    expectClean();
  });
});
