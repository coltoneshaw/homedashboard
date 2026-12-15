import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetGoals } from '@/features/goals/goalsStore';
import { renderUi } from '@/test/renderUi';
import { PersonPage } from './PersonPage';

const page = (
  <Routes>
    <Route path="/me/:personId" element={<PersonPage />} />
  </Routes>
);

describe('PersonPage', () => {
  beforeEach(() => {
    resetGoals();
  });

  it('gives a kid the next thing in big type, and switches to someone else', async () => {
    renderUi(page, { route: '/me/3' });
    expect(screen.getByRole('heading', { name: "Philip's day" })).toBeVisible();
    expect(screen.getByText("What's next")).toBeVisible();
    expect(screen.getByRole('heading', { name: 'BJJ' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'at 5:00' })).toBeVisible();
    expect(screen.getByText('Stars I earned this week')).toBeVisible();
    expect(screen.queryByText('Quick to-dos')).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('link', { name: 'Switch to Haley' }));
    expect(screen.getByRole('heading', { name: "Haley's day" })).toBeVisible();
  });

  it('earns stars when a job is ticked', async () => {
    renderUi(page, { route: '/me/3' });
    expect(screen.getByText('2 to go')).toBeVisible();
    expect(screen.getByText('4 more to earn from my jobs')).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: /Load the dishwasher/ }));
    expect(screen.getByText('1 to go')).toBeVisible();
    expect(screen.getByText('3 more to earn from my jobs')).toBeVisible();
    expect(screen.getByLabelText('5 of 8 stars')).toBeVisible();
  });

  it('gives a grown-up quick to-dos to tick and add to, and the way into Admin', async () => {
    renderUi(page, { route: '/me/1' });
    expect(screen.getByRole('link', { name: 'Admin' })).toHaveAttribute('href', '/admin');
    expect(screen.queryByText("What's next")).not.toBeInTheDocument();
    expect(screen.getByText('2 to go')).toBeVisible();

    await userEvent.type(screen.getByRole('textbox', { name: 'New to-do' }), 'Call the dentist');
    await userEvent.click(screen.getByRole('button', { name: 'Add' }));
    expect(screen.getByText('3 to go')).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: /Call the dentist/ }));
    expect(screen.getByText('2 to go')).toBeVisible();
    expect(screen.getByRole('textbox', { name: 'New to-do' })).toHaveValue('');
  });

  it("shows the person's goals and logs progress on one", async () => {
    renderUi(page, { route: '/me/3' });
    expect(screen.getByText('12 of 20 books')).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Eating out' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Open Read 20 books' }));
    const sheet = await screen.findByRole('dialog', { name: /Read 20 books/ });
    await userEvent.click(within(sheet).getByRole('button', { name: 'Log one of the books' }));
    expect(within(sheet).getByRole('heading', { name: '13 of 20 books' })).toBeVisible();
  });

  it('offers the faces when nobody has that id', async () => {
    renderUi(page, { route: '/me/99' });
    expect(screen.getByRole('heading', { name: 'Nobody here by that name' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: /Winston/ }));
    expect(screen.getByRole('heading', { name: "Winston's day" })).toBeVisible();
  });
});
