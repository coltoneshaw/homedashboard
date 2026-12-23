import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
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

  it('gives a new goal a tile though the board was arranged before it was added', async () => {
    const [first = goal(), second = goal({ id: 9, seriesId: 9, title: 'Another' })] =
      goalsHousehold().goals;
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...goalsStubs(),
        'GET /boards/{key}': () =>
          board({
            key: 'goals',
            isArranged: true,
            items: [
              { id: `goals.goal:${String(first.seriesId)}`, widget: 'goals.goal', size: '1x1' },
            ],
          }),
        'GET /goals': () => goalList({ goals: [first, second] }),
      },
    });
    expect(await screen.findByRole('button', { name: `Open ${first.title}` })).toBeVisible();
    expect(await screen.findByRole('button', { name: `Open ${second.title}` })).toBeVisible();
  });
});
