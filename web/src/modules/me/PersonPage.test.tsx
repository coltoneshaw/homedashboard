import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { PersonPage } from './PersonPage';

const page = (
  <Routes>
    <Route path="/me/:personId" element={<PersonPage />} />
  </Routes>
);

describe('PersonPage', () => {
  it('gives a kid the next thing in big type, and switches to someone else', async () => {
    stubApi(choresStubs());
    renderUi(page, { route: '/me/3' });
    expect(screen.getByRole('heading', { name: "Fi's day" })).toBeVisible();
    expect(screen.getByText("What's next")).toBeVisible();
    expect(screen.getByRole('heading', { name: 'BJJ' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'at 5:00' })).toBeVisible();
    expect(await screen.findByText("Fi's stars this week")).toBeVisible();
    expect(screen.queryByText('Quick to-dos')).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('link', { name: 'Switch to Jo' }));
    expect(screen.getByRole('heading', { name: "Jo's day" })).toBeVisible();
  });

  it("shows the person's jobs and stars from the chores board", async () => {
    stubApi(choresStubs());
    renderUi(page, { route: '/me/3' });
    expect(await screen.findByRole('checkbox', { name: /Tidy the shed/ })).toBeVisible();
    expect(screen.getByRole('checkbox', { name: /Clean the car/ })).toBeVisible();
    expect(screen.getByText('1st this week')).toBeVisible();
  });

  it("gives a grown-up quick to-dos to tick and add to; Admin is the header's, not the page's", async () => {
    renderUi(page, { route: '/me/1' });
    expect(screen.queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();
    expect(screen.queryByText("What's next")).not.toBeInTheDocument();
    expect(screen.getByText('2 to go')).toBeVisible();

    await userEvent.type(screen.getByRole('textbox', { name: 'New to-do' }), 'Call the dentist');
    await userEvent.click(screen.getByRole('button', { name: 'Add' }));
    expect(screen.getByText('3 to go')).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: /Call the dentist/ }));
    expect(screen.getByText('2 to go')).toBeVisible();
    expect(screen.getByRole('textbox', { name: 'New to-do' })).toHaveValue('');
  });

  it("shows the person's goals from the server", async () => {
    stubApi(goalsStubs());
    renderUi(page, { route: '/me/1' });
    expect(await screen.findByRole('button', { name: 'Open Read twelve books' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Open Pick the holiday' })).not.toBeInTheDocument();
  });

  it('offers the faces when nobody has that id', async () => {
    renderUi(page, { route: '/me/99' });
    expect(screen.getByRole('heading', { name: 'Nobody here by that name' })).toBeVisible();
    // The picker's face, by the name under it: the dock's face only says who is here.
    await userEvent.click(screen.getByRole('heading', { name: 'Wren' }));
    expect(screen.getByRole('heading', { name: "Wren's day" })).toBeVisible();
  });
});
