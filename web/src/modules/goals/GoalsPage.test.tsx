import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetBoards } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyBudget } from '@/test/wireFixtures';
import { GoalsPage } from './GoalsPage';
import { resetGoals } from './goalsStore';

const page = (
  <Routes>
    <Route path="/goals/:personId?" element={<GoalsPage />} />
  </Routes>
);

describe('GoalsPage', () => {
  beforeEach(() => {
    resetGoals();
    resetBoards();
  });

  it('opens on the goals the family put on the main page', () => {
    renderUi(page, { route: '/goals' });
    expect(screen.getByRole('heading', { name: 'Goals · 2027' })).toBeVisible();
    expect(screen.getByText('Intentional')).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Summer camp fund' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Physical health' })).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Read 20 books' })).not.toBeInTheDocument();
  });

  it("shows one person's goals when their face in the dock is tapped", async () => {
    renderUi(page, { route: '/goals' });
    await userEvent.click(screen.getByRole('link', { name: "Philip's goals" }));
    expect(screen.getByRole('heading', { name: "Philip's goals · 2027" })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Read 20 books' })).toBeVisible();
    expect(screen.queryByText('Intentional')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(screen.getByText('Intentional')).toBeVisible();
  });

  it('rolls the goals under an overarching goal up into it', async () => {
    renderUi(page, { route: '/goals' });
    expect(screen.getAllByText('2 of 5 on track')).toHaveLength(2);
    await userEvent.click(screen.getByRole('button', { name: 'Open Physical health' }));
    const sheet = await screen.findByRole('dialog', { name: /Physical health/ });
    expect(within(sheet).getByText('Half marathon in March')).toBeVisible();
    await userEvent.click(
      within(sheet).getByRole('button', { name: 'Open Half marathon in March from the group' }),
    );
    expect(await screen.findByRole('dialog', { name: /Half marathon in March/ })).toBeVisible();
  });

  it('draws a goal another way and moves it under another group from its settings', async () => {
    renderUi(page, { route: '/goals' });
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Pay down debt' }));
    const shows = await screen.findByRole('radiogroup', { name: 'Show Pay down debt as' });
    expect(within(shows).getByRole('radio', { name: 'Ring' })).toBeChecked();
    expect(screen.getByRole('img', { name: 'Pay down debt: 18 percent' })).toBeVisible();
    await userEvent.click(within(shows).getByRole('radio', { name: 'Big number' }));
    expect(screen.getByRole('heading', { name: '18%' })).toBeVisible();
    await userEvent.selectOptions(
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
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Move Physical health earlier' }));
    expect(titles().slice(0, 2)).toEqual(['Physical health', 'Financial health']);
    expect(await screen.findByRole('alert')).toHaveTextContent('Only on this screen');
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    await userEvent.click(
      await screen.findByRole('button', { name: 'Put Read 20 books on this page' }),
    );
    expect(screen.getByRole('heading', { name: 'Read 20 books' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Read 20 books' }));
    await userEvent.click(
      await screen.findByRole('switch', { name: 'Show on the main goals page' }),
    );
    expect(screen.queryByRole('heading', { name: 'Read 20 books' })).not.toBeInTheDocument();
  });

  it('opens a goal and logs progress on it', async () => {
    renderUi(page, { route: '/goals/3' });
    await userEvent.click(screen.getByRole('button', { name: 'Open Read 20 books' }));
    const sheet = await screen.findByRole('dialog', { name: /Read 20 books/ });
    expect(within(sheet).getByRole('heading', { name: '12 of 20 books' })).toBeVisible();
    await userEvent.click(within(sheet).getByRole('button', { name: 'Log one of the books' }));
    expect(within(sheet).getByRole('heading', { name: '13 of 20 books' })).toBeVisible();
    expect(within(sheet).getByText('Today')).toBeVisible();
  });

  it('adds a goal for the person being looked at', async () => {
    renderUi(page, { route: '/goals/4' });
    await userEvent.click(screen.getByRole('button', { name: 'Add a goal' }));
    const form = await screen.findByRole('dialog', { name: 'Add a goal' });
    expect(within(form).getByRole('checkbox', { name: 'Winston' })).toBeChecked();
    await userEvent.type(
      within(form).getByRole('textbox', { name: 'What is the goal' }),
      'Learn to swim',
    );
    await userEvent.type(within(form).getByRole('textbox', { name: 'Of what' }), 'lessons');
    await userEvent.click(within(form).getByRole('button', { name: 'Add this goal' }));
    expect(screen.getByRole('heading', { name: 'Learn to swim' })).toBeVisible();
    expect(screen.getByText('0 of 10 lessons')).toBeVisible();
  });

  it('lets a goal follow a Money pot the server sends, with nothing then to log', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    renderUi(page, { route: '/goals' });
    await userEvent.click(screen.getByRole('button', { name: 'Open Summer camp fund' }));
    const sheet = await screen.findByRole('dialog', { name: /Summer camp fund/ });
    expect(within(sheet).getByText('What has happened')).toBeVisible();
    const from = within(sheet).getByRole('combobox', {
      name: 'Summer camp fund gets its number from',
    });
    await userEvent.selectOptions(
      from,
      await within(from).findByRole('option', { name: 'Summer camp, from Money' }),
    );
    expect(within(sheet).getByText('Follows Summer camp in Money')).toBeVisible();
    expect(within(sheet).getByText('Keeps itself up')).toBeVisible();
    expect(within(sheet).getByRole('heading', { name: '42% of the way' })).toBeVisible();
    expect(within(sheet).queryByText('What has happened')).not.toBeInTheDocument();
    await userEvent.selectOptions(from, 'We keep it up ourselves');
    expect(within(sheet).getByText('What has happened')).toBeVisible();
  });

  it('adds a goal that only needs something to follow', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    renderUi(page, { route: '/goals' });
    await userEvent.click(screen.getByRole('button', { name: 'Add a goal' }));
    const form = await screen.findByRole('dialog', { name: 'Add a goal' });
    await userEvent.type(
      within(form).getByRole('textbox', { name: 'What is the goal' }),
      'Spend less eating out',
    );
    await userEvent.click(within(form).getByRole('radio', { name: 'Stay under' }));
    await userEvent.selectOptions(
      within(form).getByRole('combobox', { name: 'Where the number comes from' }),
      'Eating out budget, from Money',
    );
    await userEvent.click(within(form).getByRole('button', { name: 'Add this goal' }));
    expect(screen.getByRole('heading', { name: 'Spend less eating out' })).toBeVisible();
    expect(screen.getAllByText('Limit reached')).toHaveLength(2);
  });

  it('renames a goal and removes it', async () => {
    renderUi(page, { route: '/goals/3' });
    await userEvent.click(screen.getByRole('button', { name: 'Open Read 20 books' }));
    const sheet = await screen.findByRole('dialog', { name: /Read 20 books/ });
    await userEvent.click(within(sheet).getByRole('button', { name: 'Edit this goal' }));
    const form = await screen.findByRole('dialog', { name: 'Edit this goal' });
    const title = within(form).getByRole('textbox', { name: 'What is the goal' });
    await userEvent.clear(title);
    await userEvent.type(title, 'Read 25 books');
    await userEvent.click(within(form).getByRole('button', { name: 'Save' }));
    const renamed = await screen.findByRole('dialog', { name: /Read 25 books/ });
    await userEvent.click(within(renamed).getByRole('button', { name: 'Remove' }));
    await userEvent.click(within(renamed).getByRole('button', { name: 'Yes, remove it' }));
    expect(screen.queryByRole('heading', { name: 'Read 25 books' })).not.toBeInTheDocument();
  });

  it('makes a goal bigger from its settings', async () => {
    renderUi(page, { route: '/goals/3' });
    await userEvent.click(screen.getByRole('button', { name: 'Settings for Read 20 books' }));
    const sizes = await screen.findByRole('radiogroup', { name: 'Size of Read 20 books' });
    expect(within(sizes).getByRole('radio', { name: 'Small' })).toBeChecked();
    await userEvent.click(within(sizes).getByRole('radio', { name: 'Large' }));
    expect(within(sizes).getByRole('radio', { name: 'Large' })).toBeChecked();
  });

  it('changes how a goal is going and when it is due', async () => {
    renderUi(page, { route: '/goals/3' });
    await userEvent.click(screen.getByRole('button', { name: 'Open Read 20 books' }));
    const sheet = await screen.findByRole('dialog', { name: /Read 20 books/ });
    await userEvent.click(within(sheet).getByRole('button', { name: 'Edit this goal' }));
    const form = await screen.findByRole('dialog', { name: 'Edit this goal' });
    await userEvent.click(within(form).getByRole('radio', { name: 'Behind' }));
    await userEvent.type(within(form).getByRole('textbox', { name: 'Due' }), 'By summer');
    await userEvent.click(within(form).getByRole('button', { name: 'Save' }));
    expect(within(sheet).getByText('Behind')).toBeVisible();
    expect(within(sheet).getByText('By summer')).toBeVisible();
  });

  it('keeps the parents-only goals off the wall and counts them', () => {
    renderUi(page, { route: '/goals' });
    expect(screen.getByText('1 goal kept for the parents')).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Estate plan' })).not.toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Pay down debt' })).toBeVisible();
    expect(screen.getByText('Intentional')).toBeVisible();
  });

  it('marks time together when it happens', async () => {
    renderUi(page, { route: '/goals' });
    await userEvent.click(screen.getByRole('button', { name: 'Open Date night, once a month' }));
    const sheet = await screen.findByRole('dialog', { name: /Date night/ });
    expect(
      within(sheet).getByRole('heading', { name: '8 weeks since the last one' }),
    ).toBeVisible();
    await userEvent.click(within(sheet).getByRole('button', { name: 'We had one' }));
    expect(within(sheet).getByRole('heading', { name: 'Had one this week' })).toBeVisible();
  });

  it('never shows an amount of money', () => {
    renderUi(page, { route: '/goals' });
    expect(screen.queryByText(/\$/)).not.toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Summer camp fund: now 42 percent' })).toBeVisible();
  });
});
