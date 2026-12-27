import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleList, personList, plusAction, session } from '@/test/wireFixtures';
import type { PlusAction, Session } from '@/lib/wire';
import { App } from './App';

const everyone = ['To-do', 'Grocery item', 'Event', 'Dinner', 'Chore', 'Movie', 'Goal'];

const parent = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
const kid = session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid' });

// Meals switched off by a parent.
const mealsOff = {
  id: 'meals',
  name: 'Meals',
  about: '',
  isEnabled: false,
  isCore: false,
  pages: [],
};

describe("the dock's Add list", () => {
  // Workout is registered but starts off, so no reader sees it here.
  it.each<{
    reader: string;
    who: Session;
    off?: (typeof mealsOff)[];
    plus?: PlusAction[];
    sees: string[];
  }>([
    { reader: 'a parent', who: parent, sees: everyone },
    { reader: 'a kid', who: kid, sees: ['To-do', 'Grocery item', 'Movie'] },
    { reader: 'the wall with nobody here', who: session(), sees: everyone },
    {
      reader: 'a parent, with Meals off',
      who: parent,
      off: [mealsOff],
      sees: ['To-do', 'Event', 'Chore', 'Movie', 'Goal'],
    },
    {
      reader: "a parent, in the household's order",
      who: parent,
      plus: [
        plusAction({ id: 'movies.film', on: true }),
        plusAction({ id: 'me.todo', on: false }),
        plusAction({ id: 'fitness.workout', on: true }),
      ],
      sees: ['Movie', 'Workout', 'Grocery item', 'Event', 'Dinner', 'Chore', 'Goal'],
    },
  ])('offers $reader what they may add', async ({ who, off = [], plus = [], sees }) => {
    stubApi({
      'GET /session': () => who,
      'GET /people': () => personList(),
      'GET /modules': () => moduleList({ modules: off }),
      'GET /notices': () => ({ notices: [] }),
      'GET /plus': () => ({ actions: plus }),
    });
    renderUi(<App />, { route: '/today' });
    await userEvent.click(await screen.findByRole('button', { name: 'Add new' }));
    const list = await screen.findByRole('dialog', { name: 'Add new' });
    await expect
      .poll(() =>
        within(list)
          .getAllByRole('button')
          .map((each) => each.textContent),
      )
      .toEqual(sees);
  });
});
