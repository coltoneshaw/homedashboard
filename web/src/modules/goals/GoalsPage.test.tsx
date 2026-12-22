import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetBoards } from '@/shared/board';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi } from '@/test/renderUi';
import { stubApi } from '@/test/stubApi';
import { GoalsPage } from './GoalsPage';
import { resetGoals } from './goalsStore';

// No wait between steps: each click is one tick, not a timer.
const user = userEvent.setup({ delay: null });

const page = (
  <Routes>
    <Route path="/goals/:personId?" element={<GoalsPage />} />
  </Routes>
);

const tileOf = (name: string) => {
  const tile = screen.getByRole('heading', { name }).closest('.mantine-Paper-root');
  if (!(tile instanceof HTMLElement)) throw new TypeError(`no tile for ${name}`);
  return within(tile);
};

describe('GoalsPage', () => {
  beforeEach(() => {
    resetGoals();
    resetBoards();
    stubApi(goalsStubs());
  });

  it('opens on the goals the family put on the main page', async () => {
    renderUi(page, { route: '/goals' });
    expect(screen.getByRole('heading', { name: 'Goals · 2027' })).toBeVisible();
    expect(await screen.findByText('Our year', { selector: 'h2' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Summer camp fund' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Physical health' })).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Read 20 books' })).not.toBeInTheDocument();
  });

  it('says a goal is the family\'s with a "Family" label, not a yellow tile', () => {
    renderUi(page, { route: '/goals' });
    expect(tileOf('Summer camp fund').getByText('Family')).toBeVisible();
    // A goal a person owns says nothing of the kind.
    expect(tileOf('Eating out').queryByText('Family')).not.toBeInTheDocument();
  });

  it('keeps Our year and Sunday reset reachable from a "More" menu', async () => {
    renderUi(page, { route: '/goals' });
    await user.click(screen.getByRole('button', { name: 'More', hidden: true }));
    expect(
      await screen.findByRole('menuitem', { name: 'Our year', hidden: true }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('menuitem', { name: 'Sunday reset', hidden: true }),
    ).toBeInTheDocument();
  });

  it("shows one person's goals when they are picked under Pages in the dock", async () => {
    renderUi(page, { route: '/goals' });
    await user.click(screen.getByRole('button', { name: 'Pages' }));
    await user.click(await screen.findByRole('link', { name: "Fi's goals" }));
    expect(screen.getByRole('heading', { name: "Fi's goals · 2027" })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Read 20 books' })).toBeVisible();
    expect(screen.queryByText('Our year', { selector: 'h2' })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Back' }));
    expect(await screen.findByText('Our year', { selector: 'h2' })).toBeVisible();
  });

  it('rolls the goals under an overarching goal up into it', async () => {
    renderUi(page, { route: '/goals' });
    expect(screen.getAllByText('2 of 5 on track')).toHaveLength(2);
    await user.click(screen.getByRole('button', { name: 'Open Physical health' }));
    const sheet = await screen.findByRole('dialog', { name: /Physical health/ });
    expect(within(sheet).getByText('Half marathon in March')).toBeVisible();
    await user.click(
      within(sheet).getByRole('button', { name: 'Open Half marathon in March from the group' }),
    );
    expect(await screen.findByRole('dialog', { name: /Half marathon in March/ })).toBeVisible();
  });

  it('draws a goal another way and moves it under another group from its settings', async () => {
    renderUi(page, { route: '/goals' });
    await user.click(screen.getByRole('button', { name: 'Settings for Pay down debt' }));
    const shows = await screen.findByRole('radiogroup', { name: 'Show Pay down debt as' });
    expect(within(shows).getByRole('radio', { name: 'Ring' })).toBeChecked();
    expect(screen.getByRole('img', { name: 'Pay down debt: 18 percent' })).toBeVisible();
    await user.click(within(shows).getByRole('radio', { name: 'Big number' }));
    expect(screen.getByRole('heading', { name: '18%' })).toBeVisible();
    await user.selectOptions(
      screen.getByRole('combobox', { name: 'Pay down debt sits under' }),
      'Relational health',
    );
    expect(screen.getByText('1 of 4 on track')).toBeVisible();
  });

  it('lets a parent arrange the main page', async () => {
    renderUi(page, { route: '/goals' });
    // There is no server in this test, so the page also says the arrangement is not saved.
    const titles = () =>
      screen
        .getAllByRole('heading', { level: 4 })
        .filter((heading) => !heading.closest('[role="alert"]'))
        .map((heading) => heading.textContent);
    expect(titles().slice(0, 2)).toEqual(['Financial health', 'Physical health']);
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Move Physical health earlier' }));
    expect(titles().slice(0, 2)).toEqual(['Physical health', 'Financial health']);
    expect(await screen.findByRole('alert')).toHaveTextContent('Only on this screen');
  });

  it('lets a parent add a goal to the main page and take it off again', async () => {
    renderUi(page, { route: '/goals' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    await user.click(await screen.findByRole('button', { name: 'Put Read 20 books on this page' }));
    expect(screen.getByRole('heading', { name: 'Read 20 books' })).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Settings for Read 20 books' }));
    await user.click(await screen.findByRole('switch', { name: 'Show on the main goals page' }));
    expect(screen.queryByRole('heading', { name: 'Read 20 books' })).not.toBeInTheDocument();
  });

  it('opens a goal and logs progress on it', async () => {
    renderUi(page, { route: '/goals/3' });
    await user.click(screen.getByRole('button', { name: 'Open Read 20 books' }));
    const sheet = await screen.findByRole('dialog', { name: /Read 20 books/ });
    expect(within(sheet).getByRole('heading', { name: '12 of 20 books' })).toBeVisible();
    await user.click(within(sheet).getByRole('button', { name: 'Log one of the books' }));
    expect(within(sheet).getByRole('heading', { name: '13 of 20 books' })).toBeVisible();
    expect(within(sheet).getByText('Today')).toBeVisible();
  });

  it('adds a goal for the person being looked at', async () => {
    renderUi(page, { route: '/goals/4' });
    await user.click(screen.getByRole('button', { name: 'Add a goal' }));
    const form = await screen.findByRole('dialog', { name: 'Add a goal' });
    expect(within(form).getByRole('checkbox', { name: 'Wren' })).toBeChecked();
    await user.type(
      within(form).getByRole('textbox', { name: 'What is the goal' }),
      'Learn to swim',
    );
    await user.type(within(form).getByRole('textbox', { name: 'Of what' }), 'lessons');
    await user.click(within(form).getByRole('button', { name: 'Add this goal' }));
    expect(screen.getByRole('heading', { name: 'Learn to swim' })).toBeVisible();
    expect(screen.getByText('0 of 10 lessons')).toBeVisible();
  });

  it('renames a goal and removes it', async () => {
    renderUi(page, { route: '/goals/3' });
    await user.click(screen.getByRole('button', { name: 'Open Read 20 books' }));
    const sheet = await screen.findByRole('dialog', { name: /Read 20 books/ });
    await user.click(within(sheet).getByRole('button', { name: 'Edit this goal' }));
    const form = await screen.findByRole('dialog', { name: 'Edit this goal' });
    const title = within(form).getByRole('textbox', { name: 'What is the goal' });
    await user.clear(title);
    await user.type(title, 'Read 25 books');
    await user.click(within(form).getByRole('button', { name: 'Save' }));
    const renamed = await screen.findByRole('dialog', { name: /Read 25 books/ });
    await user.click(within(renamed).getByRole('button', { name: 'Remove' }));
    await user.click(within(renamed).getByRole('button', { name: 'Yes, remove it' }));
    expect(screen.queryByRole('heading', { name: 'Read 25 books' })).not.toBeInTheDocument();
  });

  it('makes a goal bigger from its settings', async () => {
    renderUi(page, { route: '/goals/3' });
    await user.click(screen.getByRole('button', { name: 'Settings for Read 20 books' }));
    const sizes = await screen.findByRole('radiogroup', { name: 'Size of Read 20 books' });
    expect(within(sizes).getByRole('radio', { name: 'Small' })).toBeChecked();
    await user.click(within(sizes).getByRole('radio', { name: 'Large' }));
    expect(within(sizes).getByRole('radio', { name: 'Large' })).toBeChecked();
  });

  it('changes how a goal is going and when it is due', async () => {
    renderUi(page, { route: '/goals/3' });
    await user.click(screen.getByRole('button', { name: 'Open Read 20 books' }));
    const sheet = await screen.findByRole('dialog', { name: /Read 20 books/ });
    await user.click(within(sheet).getByRole('button', { name: 'Edit this goal' }));
    const form = await screen.findByRole('dialog', { name: 'Edit this goal' });
    await user.click(within(form).getByRole('radio', { name: 'Behind' }));
    await user.type(within(form).getByRole('textbox', { name: 'Due' }), 'By summer');
    await user.click(within(form).getByRole('button', { name: 'Save' }));
    expect(within(sheet).getByText('Behind')).toBeVisible();
    expect(within(sheet).getByText('By summer')).toBeVisible();
  });

  it('keeps the parents-only goals off the wall and counts them', async () => {
    renderUi(page, { route: '/goals' });
    expect(screen.getByText('1 goal kept for the parents')).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Estate plan' })).not.toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Pay down debt' })).toBeVisible();
    expect(await screen.findByText('Our year', { selector: 'h2' })).toBeVisible();
  });

  it('marks time together when it happens', async () => {
    renderUi(page, { route: '/goals' });
    await user.click(screen.getByRole('button', { name: 'Open Date night, once a month' }));
    const sheet = await screen.findByRole('dialog', { name: /Date night/ });
    expect(
      within(sheet).getByRole('heading', { name: '8 weeks since the last one' }),
    ).toBeVisible();
    await user.click(within(sheet).getByRole('button', { name: 'We had one' }));
    expect(within(sheet).getByRole('heading', { name: 'Had one this week' })).toBeVisible();
  });

  it('never shows an amount of money', () => {
    renderUi(page, { route: '/goals' });
    expect(screen.queryByText(/\$/)).not.toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Summer camp fund: now 42 percent' })).toBeVisible();
  });
});
