import { screen, waitFor } from '@testing-library/react';
import { useSearchParams } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goal, goalAmounts, goalDetail, goalStreak, goalTrack } from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
import { GOAL_SHEET } from './goalsBoard';
import { GoalTile } from './GoalTile';

// Which sheet the address opens, and for what.
function OpenSheet() {
  const [address] = useSearchParams();
  return <p>{`${address.get('sheet') ?? 'none'} ${address.get('subject') ?? ''}`}</p>;
}

// Draws the tile of one goal with the track and goal changes given.
async function drawn({
  over = {},
  track = goalTrack(),
}: { over?: Partial<ReturnType<typeof goal>>; track?: ReturnType<typeof goalTrack> } = {}) {
  stubApi({
    ...goalsStubs(),
    ...eachSeries(() => goalDetail({ ...goal(), ...over, tracks: [track] })),
  });
  renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
  await screen.findByRole('heading', { name: over.title ?? 'Read twelve books' });
}

describe('GoalTile', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each([['1x1' as const], ['2x1' as const], ['2x2' as const]])(
    'draws the goal of its series at %s',
    async (size) => {
      stubApi(goalsStubs());
      renderUi(<GoalTile settings={{ seriesId: 1 }} size={size} />);
      expect(await screen.findByRole('heading', { name: 'Read twelve books' })).toBeVisible();
    },
  );

  it('has no Log on the tile: a goal is logged once it is open', async () => {
    await drawn();
    expect(screen.queryByRole('button', { name: /^(Log|Tick)/ })).toBeNull();
  });

  it.each([
    { name: 'behind', health: 'behind' as const, label: 'Behind', shown: true },
    { name: 'a push', health: 'push' as const, label: 'Needs a push', shown: true },
    { name: 'paused', health: 'none' as const, label: 'Paused', shown: true },
    { name: 'on track', health: 'on_track' as const, label: 'On track', shown: false },
    { name: 'done', health: 'on_track' as const, label: 'Done', shown: false },
  ])('says its word only when it asks: $name', async ({ health, label, shown }) => {
    await drawn({ track: goalTrack({ health, healthLabel: label }) });
    if (shown) expect(screen.getByText(label)).toBeVisible();
    else expect(screen.queryByText(label)).toBeNull();
  });

  it.each([
    {
      name: 'a countdown, the day it lands',
      over: { shape: 'date' as const },
      track: {},
      line: 'Thu, Dec 31',
    },
    { name: 'what is still asked', over: {}, track: {}, line: 'Add 8 books by Thu, Dec 31' },
    {
      name: 'the streak, with nothing asked',
      over: {},
      track: { streak: goalStreak({ count: 5, label: '5 week streak' }) },
      isAskless: true,
      line: '5 week streak',
    },
    {
      name: 'where it stands in words, with nothing else',
      over: {},
      track: {},
      isAskless: true,
      line: 'A third of the way there',
    },
  ])('ends on one line: $name', async ({ over, track, isAskless = false, line }) => {
    const { ask, ...rest } = goalTrack(track);
    await drawn({ over, track: isAskless || !ask ? rest : { ...rest, ask } });
    expect(screen.getByText(line)).toBeVisible();
  });

  it('drops the bar first when the tile is short, and keeps the line whole', async () => {
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.querySelector('[aria-label="4 of 12 books"]') === null ? 0 : 10;
    });
    await drawn();
    await waitFor(() => {
      expect(screen.queryByLabelText('4 of 12 books')).toBeNull();
    });
    expect(screen.getByText('Add 8 books by Thu, Dec 31')).toBeVisible();
  });

  it('draws the bar of how far when there is room', async () => {
    await drawn();
    expect(screen.getByLabelText('4 of 12 books')).toBeInTheDocument();
  });

  it('opens the goal from its title', async () => {
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() => goalDetail(goal({ id: 7, seriesId: 7, title: 'Get ready to camp' }))),
    });
    renderUi(
      <>
        <GoalTile settings={{ seriesId: 7 }} size="2x2" />
        <OpenSheet />
      </>,
    );
    const open = await screen.findByRole('button', { name: 'Open Get ready to camp' });
    open.click();
    expect(await screen.findByText(`${GOAL_SHEET} 7`)).toBeVisible();
  });

  it('says so when the goal cannot be read', async () => {
    stubApi({ ...goalsStubs(), ...eachSeries(() => refuse(500, 'Down')) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    expect(await screen.findByText('Could not load')).toBeVisible();
  });

  it('has no label heading over the title', async () => {
    await drawn();
    expect(screen.queryByRole('heading', { level: 2 })).toBeNull();
  });
});

describe('the figure a goal tile leads with', () => {
  it.each([
    { name: 'a total goal', over: {}, figure: '4', beside: 'of 12 books' },
    {
      name: 'a level goal',
      over: { shape: 'level' as const },
      track: { amounts: goalAmounts({ currentMilli: 45_000, beside: 'of 60 sec' }) },
      figure: '45',
      beside: 'of 60 sec',
    },
    {
      name: 'a checklist, from its standing',
      over: { shape: 'steps' as const },
      track: { standing: '1 of 2 steps' },
      figure: '1',
      beside: 'of 2 steps',
    },
    {
      name: 'a countdown, from its standing',
      over: { shape: 'date' as const },
      track: { standing: '21 days to go' },
      figure: '21',
      beside: 'days to go',
    },
    {
      name: 'a money goal drawn as its number, in words',
      over: { drawings: ['number' as const], unit: { ...goal().unit, kind: 'money' as const } },
      track: { standing: '$40 saved' },
      figure: undefined,
      beside: undefined,
    },
  ])('$name', async ({ over, track = {}, figure, beside = '' }) => {
    await drawn({ over, track: goalTrack(track) });
    const big = document.querySelector('[data-layout="beside"]');
    if (figure === undefined) expect(big).toBeNull();
    else {
      expect(big).toHaveTextContent(figure);
      expect(big).toHaveTextContent(beside);
    }
  });
});
