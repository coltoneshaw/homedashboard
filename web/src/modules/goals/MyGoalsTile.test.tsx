import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type * as Board from '@/shared/board';
import { NumbersHiddenContext } from '@/shared/ds';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goalList, goalRollup } from '@/test/wireFixtures';
import { GoalSheetView } from './GoalSheetView';
import { MyGoalsFor, MyGoalsTile, MyGoalsView } from './MyGoalsTile';

const opened = vi.hoisted(() => vi.fn<(id: string, subject: string) => void>());

vi.mock('@/shared/board', async (importOriginal) => ({
  ...(await importOriginal<typeof Board>()),
  useOpenSheet: () => ({ open: opened }),
}));

const { goals } = goalsHousehold();

/*
jsdom has no layout. This stands in for one: every box is `box` tall, and the nth child of a box is 40 tall and sits under the ones before it.
*/
function layout(box: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    return { top: 0, bottom: place < 0 ? box : (place + 1) * 40, height: 40 } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const rollup = goalRollup({ label: 'All on track', tone: 'good' });

describe('MyGoalsView', () => {
  it.each([
    {
      size: '1x1' as const,
      seen: ['2 goals', 'All on track', 'Next'],
      unseen: ['Read twelve books'],
    },
    {
      size: '2x1' as const,
      seen: ['Read twelve books', 'Walk three times a week'],
      unseen: ['Next'],
    },
    {
      size: '2x2' as const,
      seen: ['Read twelve books', 'Walk three times a week'],
      unseen: ['Next'],
    },
  ])('lays itself out at $size', ({ size, seen, unseen }) => {
    renderUi(<MyGoalsView goals={goals.slice(0, 2)} rollup={rollup} personId={1} size={size} />);
    for (const text of seen) expect(screen.getAllByText(text).length).toBeGreaterThan(0);
    for (const text of unseen) expect(screen.queryByText(text)).toBeNull();
  });

  it.each([
    { name: 'numbers shown: the streak reads as its count', hidden: false },
    { name: 'numbers hidden: the streak is a mark, not its count', hidden: true },
  ])('draws the 1x1 streak through Figure, $name', ({ hidden }) => {
    const [books, ...rest] = goals;
    if (!books) throw new Error('fixture has goals');
    const streaked = {
      ...books,
      tracks: books.tracks.map((track) =>
        track.personId === 1
          ? { ...track, streak: { count: 5, best: 5, label: '5 week streak' } }
          : track,
      ),
    };
    renderUi(
      <NumbersHiddenContext value={hidden}>
        <MyGoalsView goals={[streaked, ...rest]} rollup={rollup} personId={1} size="1x1" />
      </NumbersHiddenContext>,
    );
    if (hidden) {
      expect(screen.queryByText('5 week streak')).toBeNull();
      expect(screen.getAllByRole('img', { name: 'Hidden' }).length).toBeGreaterThan(0);
    } else {
      expect(screen.getByText('5 week streak')).toBeVisible();
    }
  });

  it.each([
    { box: 400, shown: 4, more: null },
    { box: 120, shown: 2, more: '+2 more' },
    { box: 40, shown: 1, more: '+3 more' },
  ])('in $box it lists $shown goals and says $more', ({ box, shown, more }) => {
    layout(box);
    renderUi(<MyGoalsView goals={goals} rollup={rollup} personId={1} size="2x1" />);
    expect(goals.filter((goal) => screen.queryByText(goal.title) !== null)).toHaveLength(shown);
    if (more) expect(screen.getByText(more)).toBeVisible();
    else expect(screen.queryByText(/more$/)).toBeNull();
  });

  it('lists every goal when the tile has no height of its own to fit them in', () => {
    // The fitting itself is a measure of the box, which a test has none of.
    renderUi(<MyGoalsView goals={goals} rollup={rollup} personId={1} size="2x1" />);
    expect(screen.queryByText(/more$/)).not.toBeInTheDocument();
    for (const goal of goals) expect(screen.getByText(goal.title)).toBeVisible();
  });
});

describe('goals the server sends', () => {
  it.each([
    {
      name: 'a parent: every goal and no flag, so no line',
      sent: goals,
      isMore: false,
      size: '2x1' as const,
      line: 0,
      hidden: [],
    },
    {
      name: 'a kid: the flag is on, so the line, and no kept title',
      sent: goals.slice(0, 2),
      isMore: true,
      size: '2x1' as const,
      line: 1,
      hidden: ['Book the ferry', 'Pick the holiday'],
    },
    {
      name: 'a kid at 1x1 with every goal kept: the line is the way to the PIN',
      sent: [],
      isMore: true,
      size: '1x1' as const,
      line: 1,
      hidden: ['Book the ferry'],
    },
    {
      name: 'a kid at 1x1 with goals shown: the kept tile carries the line',
      sent: goals.slice(0, 2),
      isMore: true,
      size: '1x1' as const,
      line: 0,
      hidden: ['Book the ferry'],
    },
  ])('$name', async ({ sent, isMore, size, line, hidden }) => {
    stubApi({
      ...goalsStubs(),
      'GET /goals': () => goalList({ goals: sent, isMoreForParents: isMore }),
    });
    renderUi(<MyGoalsFor personId={1} size={size} />);
    expect(
      await screen.findByText(
        size === '1x1' ? `${String(sent.length)} goals` : 'Read twelve books',
      ),
    ).toBeVisible();
    expect(screen.queryAllByRole('button', { name: /More for parents/ })).toHaveLength(line);
    for (const title of hidden) expect(screen.queryByText(title)).toBeNull();
  });

  it('draws nothing on a bare wall with no person', () => {
    stubApi({ ...goalsStubs() });
    renderUi(<MyGoalsTile size="2x1" settings={{}} />);
    expect(screen.queryByRole('heading')).toBeNull();
    expect(screen.queryByText(/goals/i)).toBeNull();
  });

  it('draws each goal row as a finger tall, whatever it says', async () => {
    stubApi(goalsStubs());
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    const rows = await screen.findAllByRole('button', { name: /^Open / });
    expect(rows.length).toBeGreaterThan(0);
    for (const row of rows) expect(row).toHaveClass(/tall/);
  });

  it('opens the sheet on the goal series, which then shows that goal', async () => {
    const [books, walk] = goals;
    if (!books || !walk) throw new Error('fixture has goals');
    const later = { ...walk, id: 77, seriesId: 2 };
    stubApi({ ...goalsStubs(), 'GET /goals': () => goalList({ goals: [books, later] }) });
    const first = renderUi(<MyGoalsFor personId={1} size="2x1" />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Open Walk three times a week' }),
    );
    expect(opened).toHaveBeenCalledWith('goals.goal', '2');
    first.unmount();
    const subject = opened.mock.calls.at(-1)?.[1];
    renderUi(<GoalSheetView subject={subject} onClose={vi.fn()} />);
    expect(await screen.findByText('About this goal')).toBeVisible();
    expect(screen.queryByText('No such goal')).toBeNull();
  });

  it('says so when goals cannot be read', async () => {
    stubApi({ 'GET /goals': () => refuse(500, 'Down') });
    renderUi(<MyGoalsFor personId={1} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
  });
});
