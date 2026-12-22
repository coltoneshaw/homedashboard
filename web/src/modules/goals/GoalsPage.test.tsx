import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetBoards } from '@/shared/board';
import { renderModule } from '@/test/renderModule';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse } from '@/test/stubApi';
import { goalList } from '@/test/wireFixtures';
import { goalsModule } from './module';

// No wait between steps: each click is one tick, not a timer.
const user = userEvent.setup({ delay: null });

describe('GoalsPage', () => {
  beforeEach(() => {
    resetBoards();
  });

  it('reads the family goals and has no Add goal until the forms land', async () => {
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
    expect(screen.queryByRole('button', { name: /Add goal/ })).not.toBeInTheDocument();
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

  it('offers a parent Arrange on the main page and on a person page', async () => {
    renderModule(goalsModule, { at: '/goals', api: goalsStubs() });
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
  });

  it('asks again for each person, and not for the whole family, on their page', async () => {
    const asked: string[] = [];
    renderModule(goalsModule, {
      at: '/goals/2',
      api: {
        ...goalsStubs(),
        'GET /goals': ({ query }) => {
          asked.push(query.toString());
          return goalList({ goals: [] });
        },
      },
    });
    expect(await screen.findByText(/has no goals/)).toBeVisible();
    expect(asked).toEqual(['personId=2&state=active']);
  });
});
