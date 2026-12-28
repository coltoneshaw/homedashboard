import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import {
  dayItem,
  dayLink,
  filmList,
  moduleEntry,
  moduleList,
  personDay,
  personList,
  personTodoList,
  session,
  todo,
  todoList,
} from '@/test/wireFixtures';
import { PersonPage } from './PersonPage';

// The server leaves Admin out of the dock, so these tests are about the button on the page.
// It names the family too: a page draws nobody until it has.
const noAdminTab = {
  'GET /people': () => personList(),
  'GET /modules': () =>
    moduleList({
      modules: [
        moduleEntry({
          id: 'admin',
          name: 'Admin',
          about: '',
          isEnabled: true,
          isCore: true,
          pages: [],
        }),
      ],
    }),
};

const parentHere = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
const kidHere = () => session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid' });
const wallHere = () => session({ kind: 'device', canAdmin: false });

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
              link: dayLink({ module: 'calendar', id: 'bjj' }),
            }),
          ],
        }),
    });
    renderUi(page, { route: '/me/3' });
    expect(await screen.findByRole('heading', { name: "Fi's day" })).toBeVisible();
    expect(await screen.findByText("What's next")).toBeVisible();
    expect(await screen.findByRole('heading', { name: 'BJJ' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'at 5:00' })).toBeVisible();
    expect(await screen.findByText("Fi's stars this week")).toBeVisible();
    expect(await screen.findByText('To do')).toBeVisible();
    expect(screen.queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();
    // The way back is the shell's dock, not a button on the page.
    expect(screen.queryByRole('link', { name: 'Back to Today' })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('link', { name: 'Switch to Jo' }));
    expect(screen.getByRole('heading', { name: "Jo's day" })).toBeVisible();
  });

  it('marks the face of the person whose page it is, and no page link', async () => {
    stubApi({ ...choresStubs(), 'GET /people': () => personList(), 'GET /session': wallHere });
    renderUi(page, { route: '/me/3' });
    const dock = await screen.findByRole('navigation', { name: 'Screens' });
    expect(await within(dock).findByRole('button', { name: 'Fi' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(within(dock).getByRole('button', { name: 'Jo' })).not.toHaveAttribute('aria-current');
    expect(within(dock).queryByRole('link', { current: 'page' })).not.toBeInTheDocument();
  });

  it("shows the person's jobs and stars from the chores board", async () => {
    stubApi({ ...choresStubs(), 'GET /people': () => personList() });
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

  it.each([
    { name: "a grown-up's page, for a parent", at: '/me/1', reader: parentHere, sees: true },
    { name: "a grown-up's page, for a kid", at: '/me/1', reader: kidHere, sees: true },
    { name: "a grown-up's page, at the bare wall", at: '/me/1', reader: wallHere, sees: true },
    { name: "a kid's page, for a parent", at: '/me/3', reader: parentHere, sees: false },
  ])(
    'on $name, the tile of what waits on a parent is drawn: $sees',
    async ({ at, reader, sees }) => {
      stubApi({
        ...noAdminTab,
        ...choresStubs(),
        'GET /session': reader,
        'GET /todos': () => todoList({ items: [], list: personTodoList() }),
        'GET /movies/films': () => filmList({ kept: true }),
      });
      renderUi(page, { route: at });
      expect(await screen.findByText('To do')).toBeVisible();
      if (sees) {
        // Whoever reads, the server answers with what they may see: here nothing, quietly.
        expect(await screen.findByText('Waiting for a parent')).toBeVisible();
        expect(await screen.findByText('Nobody is waiting.')).toBeVisible();
      } else {
        expect(screen.queryByText('Waiting for a parent')).not.toBeInTheDocument();
      }
    },
  );

  it("shows the person's goals from the server", async () => {
    stubApi(goalsStubs());
    renderUi(page, { route: '/me/1' });
    expect(await screen.findByRole('button', { name: 'Open Read twelve books' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Open Pick the holiday' })).not.toBeInTheDocument();
  });

  it('offers the faces when nobody has that id', async () => {
    stubApi({ 'GET /people': () => personList() });
    renderUi(page, { route: '/me/99' });
    expect(await screen.findByRole('heading', { name: 'Nobody here by that name' })).toBeVisible();
    // The picker's card, one press: the dock's face only says who is here.
    const cards = screen.getByRole('heading', { name: 'Who are you?' }).closest('section, div');
    await userEvent.click(
      within(cards?.parentElement ?? document.body).getByRole('button', { name: 'Wren' }),
    );
    expect(screen.getByRole('heading', { name: "Wren's day" })).toBeVisible();
  });

  it.each([
    { case: 'a household with a name', householdName: 'The Alder House', shown: true },
    { case: 'a household with no name', householdName: '', shown: false },
    { case: 'a session with no name at all', householdName: null, shown: false },
  ])('heads the faces with the name for $case', async ({ householdName, shown }) => {
    stubApi({
      'GET /people': () => personList(),
      'GET /session': () => session(householdName === null ? {} : { householdName }),
    });
    renderUi(page, { route: '/me/99' });
    expect(await screen.findByRole('heading', { name: 'Nobody here by that name' })).toBeVisible();
    const name = screen.queryByRole('heading', { name: 'The Alder House' });
    if (shown) expect(name).toBeVisible();
    else expect(name).not.toBeInTheDocument();
  });

  it('says the family could not be loaded, not that nobody has that id', async () => {
    stubApi({ 'GET /people': () => refuse(500, 'internal error') });
    renderUi(page, { route: '/me/3' });
    expect(await screen.findByText('Could not load the family')).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Nobody here by that name' })).toBeNull();
  });
});
