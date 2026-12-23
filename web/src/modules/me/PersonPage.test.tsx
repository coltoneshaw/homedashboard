import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  dayItem,
  personDay,
  personList,
  personTodoList,
  todo,
  todoList,
} from '@/test/wireFixtures';
import { PersonPage } from './PersonPage';

// The server leaves Admin out of the dock, so these tests are about the button on the page.
const noAdminTab = {
  'GET /modules': () => ({
    modules: [{ id: 'admin', name: 'Admin', about: '', isEnabled: true, isCore: true, pages: [] }],
  }),
};

const page = (
  <Routes>
    <Route path="/me/:personId" element={<PersonPage />} />
  </Routes>
);

describe('PersonPage', () => {
  it('gives a kid the next thing in big type and their list, and switches to someone else', async () => {
    stubApi({
      ...noAdminTab,
      ...choresStubs(),
      'GET /todos': () => todoList({ items: [], list: personTodoList() }),
      'GET /today/day': () =>
        personDay({
          items: [
            dayItem({
              id: 'bjj',
              title: 'BJJ',
              startsAt: '2026-12-14T17:00:00-06:00',
              endsAt: '2026-12-14T17:30:00-06:00',
              personIds: [3],
              link: { module: 'calendar', id: 'bjj' },
            }),
          ],
        }),
    });
    renderUi(page, { route: '/me/3' });
    expect(screen.getByRole('heading', { name: "Fi's day" })).toBeVisible();
    expect(await screen.findByText("What's next")).toBeVisible();
    expect(await screen.findByRole('heading', { name: 'BJJ' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'at 5:00' })).toBeVisible();
    expect(await screen.findByText("Fi's stars this week")).toBeVisible();
    expect(await screen.findByText('To do')).toBeVisible();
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

  it('gives a grown-up their own list from the server, and no Add while nobody is signed in', async () => {
    stubApi({
      ...noAdminTab,
      'GET /people': () =>
        personList({
          people: personList().people.map((each) => ({
            ...each,
            leftCount: each.id === 1 ? 1 : 0,
          })),
        }),
      'GET /todos': () =>
        todoList({
          items: [todo({ id: '5', title: 'Book the dentist', personId: 1 })],
          list: personTodoList({
            left: 1,
            today: [todo({ id: '5', title: 'Book the dentist', personId: 1 })],
          }),
        }),
    });
    renderUi(page, { route: '/me/1' });
    // Admin is in the dock, not on the page.
    expect(screen.queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();
    expect(screen.queryByText("What's next")).not.toBeInTheDocument();
    expect(await screen.findByRole('checkbox', { name: /Book the dentist/ })).toBeVisible();
    expect(screen.queryByRole('textbox', { name: 'New to-do' })).not.toBeInTheDocument();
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
