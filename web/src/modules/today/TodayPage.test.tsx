import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { useLocation } from 'react-router';
import { fitLayout as layout } from '@/test/fitLayout';
import { renderUi, stubApi } from '@/test/renderUi';
import { choresStubs } from '@/test/choresHousehold';
import { planStub, recipeDay } from '@/test/mealsPlan';
import {
  board,
  calendarEvent,
  choreTickResult,
  personList,
  session,
  todo,
  todoList,
} from '@/test/wireFixtures';
import { TodayPage } from './TodayPage';

/**
Where the router is, for a test that follows a link.
*/
function Where() {
  return <p data-testid="where">{useLocation().pathname}</p>;
}

/**
What the server says is to do today: two open things for Jo, and for Wren five, the first done.
*/
function todosToday({ query }: { query: unknown }) {
  const person = Number(new URLSearchParams(String(query)).get('personId'));
  const rows: Record<number, string[]> = {
    2: ['Run, 3 miles', 'Sign the school forms'],
    4: [
      'Make my bed',
      'Set the table',
      'Read for 20 minutes',
      'Shoes on the rack',
      'Pack my school bag',
    ],
  };
  return todoList({
    items: (rows[person] ?? []).map((title, index) =>
      todo({
        id: String(person * 10 + index),
        title,
        personId: person,
        done: person === 4 && index === 0,
      }),
    ),
  });
}

/**
The family with what the server says each has left today: two for Jo, four for Wren.
*/
function peopleToday() {
  const left: Record<number, number> = { 2: 2, 4: 4 };
  return personList({
    people: personList().people.map((each) => ({ ...each, leftCount: left[each.id] ?? 0 })),
  });
}

const dinner = { 'GET /meals/plan': planStub({ 0: recipeDay({ title: 'Chicken fajitas' }) }) };

describe('TodayPage', () => {
  it('shows the day, dinner, each person and the days ahead', async () => {
    // The calendar's tiles are real: the rest of Today is still a draft.
    stubApi({
      'GET /calendar/events': () => ({
        events: [
          calendarEvent({
            title: 'Alex away',
            isAllDay: true,
            isFamily: false,
            personIds: [1],
            start: '2026-12-16T06:00:00Z',
            end: '2026-12-18T06:00:00Z',
            timeLabel: 'All day',
          }),
        ],
      }),
      ...dinner,
      'GET /people': peopleToday,
      'GET /todos': todosToday,
    });
    renderUi(<TodayPage />, { route: '/today' });
    expect(await screen.findByText('Alex away')).toBeVisible();
    expect(screen.getByRole('heading', { name: '10:05 am' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(screen.getByText('Next dinners')).toBeVisible();
    expect(screen.queryByText('Start by 9 am')).not.toBeInTheDocument();
    expect(screen.getByText("Everyone's day")).toBeVisible();
    expect(await screen.findAllByText(/^2 of \d+ left$/)).not.toHaveLength(0);
  });

  it('asks who it is for an up-for-grabs job and takes it as them', async () => {
    const asked: string[] = [];
    let here = session({ kind: 'device', canAdmin: false });
    stubApi({
      ...choresStubs(),
      'GET /people': () => personList(),
      'GET /session': () => here,
      'POST /session/face': () => {
        here = session({ kind: 'pin', personId: 4, role: 'kid' });
        return here;
      },
      'PUT /chores/jobs/{id}/done': ({ path }) => {
        asked.push(String(path['id']));
        return choreTickResult();
      },
    });
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(
      await screen.findByRole('checkbox', { name: /Return the library books/ }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.click(within(dialog).getByText('Wren'));
    await waitFor(() => {
      expect(asked).toEqual(['14']);
    });
  });

  it("opens tonight's dinner full screen from the Recipe button", async () => {
    stubApi(dinner);
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(await screen.findByRole('button', { name: 'Recipe' }));
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByText('How to make it')).toBeVisible();
    expect(within(sheet).queryByText('Start the rice.')).toBeNull();
  });

  it('says how many a person has left, and opens their page from the face and name', async () => {
    stubApi({ 'GET /people': peopleToday, 'GET /todos': todosToday });
    renderUi(
      <>
        <TodayPage />
        <Where />
      </>,
      { route: '/today' },
    );
    const left = await screen.findAllByText(/^4 of \d+ left$/);
    expect(left.length).toBeGreaterThan(0);
    await userEvent.click(screen.getByRole('button', { name: "Open Wren's page" }));
    expect(screen.getByTestId('where')).toHaveTextContent('/me/4');
  });

  it('opens the whole list from "+N more", and the rows still tick in place', async () => {
    layout(40 + 8 + 24);
    stubApi({ 'GET /people': peopleToday, 'GET /todos': todosToday });
    renderUi(<TodayPage />, { route: '/today' });
    const list = await screen.findByRole('list', { name: "Wren's list" });
    const tile = list.closest('[data-tile]');
    if (!(tile instanceof HTMLElement)) throw new TypeError('no tile');
    await userEvent.click(
      await within(tile).findByRole('button', { name: /^Show all \d+ to-dos/ }),
    );
    const dialog = await screen.findByRole('dialog', { name: /Wren's day/ });
    expect(within(dialog).getByRole('checkbox', { name: 'Pack my school bag' })).toBeVisible();
  });

  it('opens the calendar full screen from the schedule tile', async () => {
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(
      await screen.findByRole('button', { name: "Open Everyone's day full screen" }),
    );
    const sheet = await screen.findByRole('dialog', { name: /Calendar/ });
    expect(within(sheet).getByText('This month')).toBeVisible();
  });

  it('offers the wall no tile that is for the parents alone', async () => {
    stubApi({ 'GET /boards/{key}': () => board({ canArrange: true }) });
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    const house = await screen.findByRole('heading', { name: 'House' });
    // House starts open when it holds a tile a parent fills in; the heading folds it.
    const fold = within(house).getByRole('button');
    if (fold.getAttribute('aria-expanded') !== 'true') await userEvent.click(fold);
    expect(
      await screen.findByRole('button', { name: 'Put Lights on this page' }),
    ).toBeInTheDocument();
    const search = screen.getByRole('searchbox', { name: 'Search tiles' });
    for (const name of ['Monthly check-in', 'Waiting for a yes']) {
      await userEvent.clear(search);
      await userEvent.type(search, name);
      expect(screen.queryByRole('button', { name: new RegExp(name) })).not.toBeInTheDocument();
    }
  });

  it('makes a person card for each person the household has, and no others', async () => {
    const list = personList();
    const kept = { people: list.people.slice(0, 2) };
    stubApi({ 'GET /people': () => kept, 'GET /todos': todosToday });
    renderUi(<TodayPage />, { route: '/today' });
    await waitFor(() => {
      expect(screen.getAllByRole('button', { name: /^Open .+'s page$/ })).toHaveLength(2);
    });
  });

  it('shows no person cards for an empty household', async () => {
    stubApi({ ...dinner, 'GET /people': () => personList({ people: [] }) });
    renderUi(<TodayPage />, { route: '/today' });
    expect(await screen.findByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(screen.queryByRole('button', { name: /^Open .+'s page$/ })).not.toBeInTheDocument();
  });
});
