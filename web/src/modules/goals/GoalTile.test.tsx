import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goal, goalDetail, goalStreak, goalTrack } from '@/test/wireFixtures';
import { GoalTile } from './GoalTile';

const step = (id: number, title: string, isDone: boolean) => ({
  id,
  title,
  sortOrder: id,
  isGate: false,
  isDone,
});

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
    stubApi({ ...goalsStubs(), 'GET /goal-series/{id}': () => detail });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    await screen.findByRole('heading', { name: 'Read twelve books' });
    if (shown) expect(await screen.findByText(shown)).toBeVisible();
    else expect(screen.queryByText(/streak/)).toBeNull();
  });

  it('in a 1x1 with no room for its drawing still says the goal and its number', async () => {
    // Every box is a pixel too short, so the tile gives way to its least.
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(1);
    const detail = goalDetail({ tracks: [goalTrack({ standing: '4 of 12 books' })] });
    stubApi({ ...goalsStubs(), 'GET /goal-series/{id}': () => detail });
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="1x1" />);
    expect(await screen.findByRole('heading', { name: detail.title })).toBeVisible();
    expect(screen.getByText('4 of 12 books')).toBeVisible();
  });

  it('says so when the goal cannot be read', async () => {
    stubApi({ ...goalsStubs(), 'GET /goal-series/{id}': () => refuse(500, 'Down') });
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
      name: 'only how many when no step fits',
      room: 0,
      steps: 3,
      visible: [],
      hidden: ['Step 1'],
      more: '3 steps',
    },
  ])('draws a checklist: $name', async ({ room, steps, visible, hidden, more }) => {
    fitLayout(room);
    const items = Array.from({ length: steps }, (_, index) =>
      step(index + 1, `Step ${String(index + 1)}`, false),
    );
    stubApi({
      ...goalsStubs(),
      'GET /goal-series/{id}': () =>
        goalDetail({
          ...goal({ id: 7, seriesId: 7, title: 'Get ready to camp', shape: 'steps' }),
          steps: items,
        }),
    });
    renderUi(<GoalTile settings={{ seriesId: 7 }} size="2x1" />);
    expect(await screen.findByRole('heading', { name: 'Get ready to camp' })).toBeVisible();
    for (const title of visible) expect(screen.getByText(title)).toBeVisible();
    for (const title of hidden) expect(screen.queryByText(title)).not.toBeInTheDocument();
    if (more) expect(screen.getByText(more)).toBeVisible();
    else expect(screen.queryByText(/^\+\d+ more$|^\d+ steps$/)).not.toBeInTheDocument();
  });
});
