import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useSearchParams } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import {
  goal,
  goalAmounts,
  goalAmountsOpen,
  goalUnit,
  goalCell,
  goalDetail,
  goalStreak,
  goalTrack,
} from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
import { GOAL_SHEET } from './goalsBoard';
import { GoalTile } from './GoalTile';

const step = (id: number, title: string, isDone: boolean) => ({
  id,
  title,
  sortOrder: id,
  isGate: false,
  isDone,
});

// Which sheet the address opens, and for what.
function OpenSheet() {
  const [address] = useSearchParams();
  return <p>{`${address.get('sheet') ?? 'none'} ${address.get('subject') ?? ''}`}</p>;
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

  it.each([
    { name: 'a streak of five', count: 5, shown: '5 week streak' },
    { name: 'a streak of zero', count: 0, shown: undefined },
  ])('draws $name under a 1x1 tile', async ({ count, shown }) => {
    const streak = goalStreak({ count, best: 5, label: `${String(count)} week streak` });
    const detail = goalDetail({ tracks: [goalTrack({ streak })] });
    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    await screen.findByRole('heading', { name: 'Read twelve books' });
    if (shown) expect(await screen.findByText(shown)).toBeVisible();
    else expect(screen.queryByText(/streak/)).toBeNull();
  });

  // A source the wall could not read: the server sends its words in place of the pace chip.
  // A goal whose people have all left: the server says the day it ended on each
  // track; a goal tracked for each person sends none, and the screen says it.
  it.each([
    { name: 'a source not read three days ago', label: 'Not read since Dec 24' },
    { name: 'a source never read', label: 'Not read yet' },
    { name: 'a goal everyone has left', label: 'Ended Mar 10', endedOn: '2026-03-10' },
    {
      name: 'a goal everyone has left, with no tracks',
      label: 'Ended Mar 10',
      endedOn: '2026-03-10',
      hasNoTracks: true,
    },
  ])('says $name, in place of the pace', async ({ label, endedOn, hasNoTracks = false }) => {
    const detail = goalDetail({
      ...(endedOn !== undefined && { endedOn }),
      tracks: hasNoTracks ? [] : [goalTrack({ health: 'none', healthLabel: label, tone: 'quiet' })],
    });
    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    expect(await screen.findByText(label)).toBeVisible();
    expect(screen.getAllByText(label)).toHaveLength(1);
    expect(screen.queryByText('Behind')).toBeNull();
  });

  // A goal with no owner is the household's; one whose owners have all left is no one's now.
  it.each([
    { name: 'a household goal', audience: 'household' as const, isFamily: true },
    { name: 'a goal everyone has left', audience: 'people' as const, isFamily: false },
  ])(
    "says Family beside the chip of $name only when it is the household's",
    async ({ audience, isFamily }) => {
      const detail = goalDetail({
        ownerIds: [],
        audience,
        ...(audience === 'people' && { endedOn: '2026-03-10' }),
      });
      stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
      renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
      expect(await screen.findByText(detail.title)).toBeVisible();
      expect(screen.queryByText('Family') !== null).toBe(isFamily);
    },
  );

  // A bare track says the days left to a due day, but not once the goal has ended.
  it.each([
    { name: 'a countdown', endedOn: undefined, isToGo: true },
    { name: 'a goal everyone has left', endedOn: '2026-03-10', isToGo: false },
  ])('says the days to go of $name only while it runs', async ({ endedOn, isToGo }) => {
    const detail = goalDetail({
      dueOn: '2027-01-08',
      daysLeft: 12,
      tracks: [],
      ...(endedOn !== undefined && { endedOn }),
    });
    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    expect(await screen.findByText(detail.title)).toBeVisible();
    expect(screen.queryByText('12 days to go') !== null).toBe(isToGo);
  });

  // The server sends no cells for a goal nobody can tick: no strip, no empty row.
  it.each([
    { name: 'a goal with its week', cells: [goalCell()], isDrawn: true },
    { name: 'an ended goal', cells: [], isDrawn: false },
  ])('draws the week strip of $name only when it has days', async ({ cells, isDrawn }) => {
    const detail = goalDetail({ drawings: ['days'], tracks: [goalTrack({ cells })] });
    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    expect(await screen.findByText(detail.title)).toBeVisible();
    expect(screen.queryByRole('img', { name: new RegExp(detail.title) }) !== null).toBe(isDrawn);
  });

  // A 1x1 gives way a part at a time: the streak first, then the drawing,
  // whose place the goal's number takes. `over` is what does not fit.
  it.each([
    {
      name: 'all of it fits',
      over: 'nothing',
      hasStreak: true,
      hasDrawing: true,
      isShort: false,
      hasStanding: false,
    },
    {
      name: 'the streak does not',
      over: 'streak',
      hasStreak: false,
      hasDrawing: true,
      isShort: false,
      hasStanding: false,
    },
    {
      name: 'the drawing does not either',
      over: 'drawing',
      hasStreak: false,
      hasDrawing: false,
      isShort: false,
      hasStanding: true,
    },
    {
      name: 'the whole title does not either',
      over: 'all',
      hasStreak: false,
      hasDrawing: false,
      isShort: true,
      hasStanding: true,
    },
    {
      name: 'the number does not either',
      over: 'standing',
      hasStreak: false,
      hasDrawing: false,
      isShort: true,
      hasStanding: false,
      isHeard: true,
    },
  ])(
    'a 1x1 where $name',
    async ({ over, hasStreak, hasDrawing, isShort, hasStanding, isHeard }) => {
      const order = ['nothing', 'streak', 'drawing', 'all', 'standing'];
      vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
        this: HTMLElement,
      ) {
        const reach = order.indexOf(over);
        const hasLong = this.querySelector('[style*="--title-line-clamp: 1"]') === null;
        const isOver =
          (reach >= 1 && this.textContent.includes('week streak')) ||
          (reach >= 2 && this.querySelector('[role="progressbar"]') !== null) ||
          (reach >= 3 && hasLong && this.textContent.includes('4 of 12 books')) ||
          (reach >= 4 && this.textContent.includes('4 of 12 books'));
        return isOver ? 1 : 0;
      });
      const streak = goalStreak({ count: 5, best: 5, label: '5 week streak' });
      const detail = goalDetail({ tracks: [goalTrack({ streak, standing: '4 of 12 books' })] });
      stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
      renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
      expect(await screen.findByRole('heading', { name: detail.title })).toBeVisible();
      expect(screen.queryByText('5 week streak') !== null).toBe(hasStreak);
      expect(screen.queryByRole('progressbar') !== null).toBe(hasDrawing);
      // Drawn or not, the tile says how far the goal is.
      await waitFor(() => {
        const said = screen.queryByText('4 of 12 books');
        // At the floor the number is left for a screen reader, drawn nowhere.
        if (isHeard) expect(said?.className).toMatch(/VisuallyHidden/);
        else expect(said !== null).toBe(hasStanding);
      });
      // Last, the title holds to one line, whole a press away.
      const heading = screen.getByRole('heading', { name: detail.title });
      expect(heading.style.getPropertyValue('--title-line-clamp')).toBe(isShort ? '1' : '2');
      expect(heading.dataset['wholeOnTap']).toBeDefined();
    },
  );

  it('a 2x1 with no room even for its drawing draws the title alone, never a cut line', async () => {
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.querySelector('[role="progressbar"]') === null ? 0 : 1;
    });
    const detail = goalDetail({ tracks: [goalTrack({ standing: '4 of 12 books' })] });
    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    expect(await screen.findByRole('heading', { name: detail.title })).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('progressbar')).toBeNull();
    });
    // The drawing is gone, its number is still said to a screen reader.
    expect(screen.getByText('4 of 12 books').className).toMatch(/VisuallyHidden/);
  });

  it('opens the goal from its title, which is a finger tall at the wall', async () => {
    fitLayout(0);
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() => goalDetail(goal({ id: 7, seriesId: 7, title: 'Get ready to camp' }))),
    });
    renderUi(<GoalTile settings={{ seriesId: 7 }} size="2x2" />);
    expect(await screen.findByRole('button', { name: 'Open Get ready to camp' })).toHaveClass(
      /press/,
    );
  });

  it('opens the goal from the line that counts its steps', async () => {
    fitLayout(fitRow + fitGap + fitLine);
    const items = [1, 2, 3].map((id) => step(id, `Step ${String(id)}`, false));
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...goal({ id: 7, seriesId: 7, title: 'Get ready to camp', shape: 'steps' }),
          steps: items,
        }),
      ),
    });
    renderUi(
      <>
        <GoalTile settings={{ seriesId: 7 }} size="2x1" />
        <OpenSheet />
      </>,
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Show all 3 steps' }));
    expect(screen.getByText(`${GOAL_SHEET} 7`)).toBeInTheDocument();
  });

  it.each([
    { name: 'a gate step', isGate: true, hasLock: true },
    { name: 'an ordinary step', isGate: false, hasLock: false },
  ])('marks $name: lock $hasLock', async ({ isGate, hasLock }) => {
    fitLayout(400);
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...goal({ id: 7, seriesId: 7, title: 'Get ready to camp', shape: 'steps' }),
          steps: [
            { ...step(1, 'Parent signs off', false), isGate },
            step(2, 'Pack the tent', false),
          ],
        }),
      ),
    });
    renderUi(<GoalTile settings={{ seriesId: 7 }} size="2x2" />);
    await screen.findByText('Pack the tent');
    expect(screen.queryAllByLabelText('Only a parent ticks this')).toHaveLength(hasLock ? 1 : 0);
  });

  it('counts the steps on a small tile', async () => {
    fitLayout(400);
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...goal({ id: 7, seriesId: 7, title: 'Get ready to camp', shape: 'steps' }),
          tracks: [goalTrack({ standing: '1 of 2 steps' })],
          steps: [step(1, 'Pack the tent', true), step(2, 'Buy the food', false)],
        }),
      ),
    });
    renderUi(<GoalTile settings={{ seriesId: 7 }} size="1x1" />);
    expect(await screen.findByText('1 of 2 steps')).toBeVisible();
    expect(screen.getByText('Buy the food')).toBeVisible();
  });

  it('draws the words beside the big number as the server sent them', async () => {
    const detail = goalDetail({
      ...goal({ drawings: ['number'] }),
      tracks: [
        goalTrack({
          amounts: goalAmountsOpen({ targetMilli: 5000, beside: 'of 5 pull-ups' }),
        }),
      ],
    });
    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x2" />);
    expect(await screen.findByText('of 5 pull-ups')).toBeVisible();
  });

  it.each([
    { name: 'shows the figure for money drawn as a bar', drawing: 'bar', isFigure: true },
    { name: 'leaves money drawn as its number to its drawing', drawing: 'number', isFigure: false },
  ] as const)('$name', async ({ drawing, isFigure }) => {
    fitLayout(400);
    const detail = goalDetail({
      ...goal({ drawings: [drawing], unit: goalUnit({ kind: 'money', label: 'dollars' }) }),
      tracks: [
        goalTrack({
          amounts: goalAmountsOpen({
            currentMilli: 123_000,
            targetMilli: 500_000,
            beside: 'of $500',
          }),
        }),
      ],
    });
    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x2" />);
    await screen.findAllByText(detail.title);
    expect(screen.queryAllByText('123')).toHaveLength(isFigure ? 1 : 0);
  });

  it('says so when the goal cannot be read', async () => {
    stubApi({ ...goalsStubs(), ...eachSeries(() => refuse(500, 'Down')) });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    expect(await screen.findByText('Could not load')).toBeVisible();
  });

  it.each([
    {
      name: 'every step when there is room',
      room: 400,
      steps: 3,
      visible: ['Step 1', 'Step 2', 'Step 3'],
      hidden: [],
      more: null,
    },
    {
      name: 'the steps that fit whole, then how many more',
      room: fitRow + fitGap + fitLine,
      steps: 3,
      visible: ['Step 1'],
      hidden: ['Step 2', 'Step 3'],
      more: '+2 more',
    },
    {
      name: 'the standing line alone, never a cut count line, when no step fits',
      room: 0,
      steps: 3,
      visible: [goalTrack().standing],
      hidden: ['Step 1'],
      more: null,
    },
  ])('draws a checklist: $name', async ({ room, steps, visible, hidden, more }) => {
    fitLayout(room);
    // The last step is done, so it stays last: what is still to do comes first.
    const items = Array.from({ length: steps }, (_, index) =>
      step(index + 1, `Step ${String(index + 1)}`, index === steps - 1),
    );
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() =>
        goalDetail({
          ...goal({ id: 7, seriesId: 7, title: 'Get ready to camp', shape: 'steps' }),
          steps: items,
        }),
      ),
    });
    renderUi(<GoalTile settings={{ seriesId: 7 }} size="2x1" />);
    expect(await screen.findByRole('heading', { name: 'Get ready to camp' })).toBeVisible();
    for (const title of visible) expect(screen.getByText(title)).toBeVisible();
    for (const title of hidden) expect(screen.queryByText(title)).not.toBeInTheDocument();
    if (more) expect(screen.getByText(more)).toBeVisible();
    else expect(screen.queryByText(/^\+\d+ more$|^\d+ steps$/)).not.toBeInTheDocument();
  });
});

describe('the figure a goal tile leads with', () => {
  it.each([
    { name: 'a total goal', over: {}, figure: '4', beside: 'of 12 books' },
    {
      name: 'a goal drawn as its number, on the common line',
      over: { drawings: ['number' as const] },
      figure: '4',
      beside: 'of 12 books',
    },
    {
      name: 'a checklist',
      over: { shape: 'steps' as const },
      figure: undefined,
      beside: undefined,
    },
    {
      name: 'a level goal',
      over: { shape: 'level' as const },
      track: { amounts: goalAmounts({ currentMilli: 45_000, beside: 'of 60 sec' }) },
      figure: '45',
      beside: 'of 60 sec',
    },
    {
      name: 'a cap, at most',
      over: {},
      track: { amounts: goalAmounts({ currentMilli: 2000, beside: 'of at most 3 hours' }) },
      figure: '2',
      beside: 'of at most 3 hours',
    },
    { name: 'a date goal', over: { shape: 'date' as const }, figure: undefined, beside: undefined },
    {
      name: 'a goal sent no amounts',
      over: {},
      isBare: true,
      figure: undefined,
      beside: undefined,
    },
  ])('$name', async ({ over, track = {}, isBare = false, figure, beside = '' }) => {
    const { amounts, ...rest } = goalTrack(track);
    const sent = isBare || !amounts ? rest : { ...rest, amounts };
    stubApi({
      ...goalsStubs(),
      ...eachSeries(() => goalDetail({ ...goal(), ...over, tracks: [sent] })),
    });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    await screen.findByRole('heading', { name: 'Read twelve books' });
    const big = document.querySelector('[data-layout="beside"]');
    if (figure === undefined) expect(big).toBeNull();
    else {
      expect(big).toHaveTextContent(figure);
      expect(big).toHaveTextContent(beside);
    }
  });

  it('has no label heading over the title', async () => {
    stubApi(goalsStubs());
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    await screen.findByRole('heading', { name: 'Read twelve books' });
    expect(screen.queryByRole('heading', { level: 2 })).toBeNull();
  });
});
