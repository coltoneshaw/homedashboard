import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse } from '@/test/stubApi';
import { board, goal, goalDetail, goalList } from '@/test/wireFixtures';
import { goalsModule } from './module';

// No wait between steps: each click is one tick, not a timer.
const user = userEvent.setup({ delay: null });

describe('GoalsPage', () => {
  it('reads the family goals', async () => {
    const asked: string[] = [];
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...goalsStubs(),
        'GET /goals': ({ query }) => {
          asked.push(query.toString());
          return goalList({ goals: [] });
        },
      },
    });
    expect(await screen.findByRole('heading', { name: 'Goals' })).toBeVisible();
    expect(await screen.findByText('No goals yet')).toBeVisible();
    expect(asked).toEqual(['state=active']);
  });

  it("puts Our year on the main page, and not on a person's", async () => {
    const { unmount } = renderModule(goalsModule, { at: '/goals', api: goalsStubs() });
    expect(await screen.findByText('Our year', { selector: 'h2' })).toBeVisible();
    unmount();
    renderModule(goalsModule, { at: '/goals/3', api: goalsStubs() });
    expect(await screen.findByRole('heading', { name: "Fi's goals" })).toBeVisible();
    expect(screen.queryByText('Our year', { selector: 'h2' })).not.toBeInTheDocument();
  });

  it("asks for one person's goals on their page", async () => {
    const asked: string[] = [];
    renderModule(goalsModule, {
      at: '/goals/3',
      api: {
        ...goalsStubs(),
        'GET /goals': ({ query }) => {
          asked.push(query.toString());
          return goalList({ goals: [] });
        },
      },
    });
    expect(await screen.findByRole('heading', { name: "Fi's goals" })).toBeVisible();
    expect(await screen.findByText('Fi has no goals')).toBeVisible();
    expect(asked).toEqual(['personId=3&state=active']);
  });

  it('says so when the goals cannot be read', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: { ...goalsStubs(), 'GET /goals': () => refuse(500, 'Down') },
    });
    expect(await screen.findByText('Could not load the goals')).toBeVisible();
  });

  it('keeps Our year and Sunday reset reachable from a "More" menu', async () => {
    renderModule(goalsModule, { at: '/goals', api: goalsStubs() });
    await user.click(await screen.findByRole('button', { name: 'More', hidden: true }));
    expect(
      await screen.findByRole('menuitem', { name: 'Our year', hidden: true }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('menuitem', { name: 'Sunday reset', hidden: true }),
    ).toBeInTheDocument();
  });

  it('starts the main page on the goals of the family, one tile each', async () => {
    renderModule(goalsModule, { at: '/goals', api: goalsStubs() });
    for (const title of [
      'Read twelve books',
      'Walk three times a week',
      'Book the ferry',
      'Pick the holiday',
    ]) {
      expect(await screen.findByRole('heading', { name: title })).toBeVisible();
    }
  });

  it("says a goal nobody owns is the family's", async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...goalsStubs(),
        'GET /goals': () =>
          goalList({
            goals: [goal({ id: 9, seriesId: 9, title: 'Clear the garage', ownerIds: [] })],
          }),
        'GET /goal-series/{id}': () =>
          goalDetail(goal({ id: 9, seriesId: 9, title: 'Clear the garage', ownerIds: [] })),
      },
    });
    expect(await screen.findByRole('heading', { name: 'Clear the garage' })).toBeVisible();
    expect(screen.getByText('Family')).toBeVisible();
  });

  it("shows one person's goals when they are picked in the dock", async () => {
    renderModule(goalsModule, { at: '/goals/2', api: goalsStubs() });
    expect(await screen.findByRole('heading', { name: 'Pick the holiday' })).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Our year' })).not.toBeInTheDocument();
  });

  it('keeps what is behind the PIN to a line, with no count', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: { ...goalsStubs(), 'GET /goals': () => goalList({ goals: [], isMoreForParents: true }) },
    });
    expect(await screen.findByRole('button', { name: /More for parents/ })).toBeVisible();
  });

  it('lets a parent arrange the main page', async () => {
    renderModule(goalsModule, { at: '/goals', api: goalsStubs() });
    const titles = () =>
      screen
        .getAllByRole('heading', { level: 4 })
        .map((heading) => heading.textContent)
        .filter((text) => text !== 'Our year');
    await screen.findByRole('heading', { name: 'Pick the holiday' });
    const before = titles();
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(
      await screen.findByRole('button', { name: `Move ${before[1] ?? ''} earlier` }),
    );
    expect(titles().slice(0, 2)).toEqual([before[1], before[0]]);
  });
});

// A board arranged on 1 June 2026 with Alpha on it. Beta was made after, Gamma before and left off.
const alpha = goal({ id: 1, seriesId: 1, title: 'Alpha goal', createdAt: '2026-01-05T14:00:00Z' });
const gamma = goal({ id: 3, seriesId: 3, title: 'Gamma goal', createdAt: '2026-02-01T14:00:00Z' });
const beta = goal({ id: 2, seriesId: 2, title: 'Beta goal', createdAt: '2026-07-01T14:00:00Z' });
const alphaTile = {
  id: 'goals.goal:1',
  widget: 'goals.goal',
  size: '1x1',
  settings: { seriesId: 1 },
};
const betaTile = {
  id: 'goals.goal:2',
  widget: 'goals.goal',
  size: '1x1',
  settings: { seriesId: 2 },
};

function arrangedGoals(answer: Parameters<typeof board>[0], put?: (body: unknown) => void) {
  renderModule(goalsModule, {
    at: '/goals',
    api: {
      ...goalsStubs(),
      'GET /boards/{key}': () => board({ key: 'goals', canArrange: true, ...answer }),
      'PUT /boards/{key}': ({ body }) => {
        put?.(body);
        return board({ key: 'goals', isArranged: true, canArrange: true, items: body.items });
      },
      'GET /goals': () => goalList({ goals: [gamma, beta, alpha] }),
      'GET /goal-series/{id}': ({ path }) =>
        goalDetail(
          [alpha, beta, gamma].find((each) => String(each.seriesId) === path['id']) ?? alpha,
        ),
    },
  });
}

const titlesOnBoard = () =>
  screen
    .getAllByRole('heading', { level: 4 })
    .map((heading) => heading.textContent)
    .filter((text) => text !== 'Our year');

describe('GoalsPage on an arranged board', () => {
  it('adds a tile for a goal made since the board was last saved, after the saved ones', async () => {
    arrangedGoals({ isArranged: true, savedAt: '2026-06-01T00:00:00Z', items: [alphaTile] });
    await screen.findByRole('heading', { name: 'Beta goal' });
    expect(titlesOnBoard()).toEqual(['Alpha goal', 'Beta goal']);
  });

  it('keeps a goal that was left off when it was older than the save', async () => {
    arrangedGoals({ isArranged: true, savedAt: '2026-06-01T00:00:00Z', items: [alphaTile] });
    await screen.findByRole('heading', { name: 'Beta goal' });
    expect(screen.queryByRole('heading', { name: 'Gamma goal' })).not.toBeInTheDocument();
  });

  it('keeps the order a parent arranged', async () => {
    arrangedGoals({
      isArranged: true,
      savedAt: '2026-08-01T00:00:00Z',
      items: [betaTile, alphaTile],
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    expect(titlesOnBoard()).toEqual(['Beta goal', 'Alpha goal']);
  });

  it('shows every goal on a board nobody has arranged', async () => {
    arrangedGoals({ isArranged: false, items: [] });
    await screen.findByRole('heading', { name: 'Beta goal' });
    expect(titlesOnBoard().toSorted((a, b) => a.localeCompare(b))).toEqual([
      'Alpha goal',
      'Beta goal',
      'Gamma goal',
    ]);
  });

  it('sends the board as drawn, the new tile included, with whatever is saved', async () => {
    const sent: { items: { id: string }[] }[] = [];
    arrangedGoals(
      { isArranged: true, savedAt: '2026-06-01T00:00:00Z', items: [alphaTile] },
      (body) => {
        sent.push(body as { items: { id: string }[] });
      },
    );
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(await screen.findByRole('button', { name: 'Take Alpha goal off this page' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.items.map((item) => item.id)).toEqual(['goals.goal:2']);
  });
});
