import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { AdminPage } from '@/modules/admin/AdminPage';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleList, plusAction } from '@/test/wireFixtures';
import type { PlusAction } from '@/lib/wire';

const mealsOff = {
  id: 'meals',
  name: 'Meals',
  about: '',
  isEnabled: false,
  isCore: false,
  pages: [],
};
const on = (id: string, isOn = true): PlusAction => plusAction({ id, on: isOn });
// Dinner's module is off and old.thing is no action this build knows: neither is drawn.
const held = [on('meals.dinner'), on('old.thing'), on('me.todo'), on('movies.film')];

describe('Admin, Plus button', () => {
  it.each<{ does: string; act: () => Promise<void>; first: PlusAction[] }>([
    {
      does: 'moves Movie up',
      act: () => userEvent.click(screen.getByRole('button', { name: 'Move Movie up' })),
      first: [on('meals.dinner'), on('old.thing'), on('movies.film'), on('me.todo')],
    },
    {
      does: 'switches Movie off',
      act: () => userEvent.click(screen.getByRole('switch', { name: 'Movie' })),
      first: [on('meals.dinner'), on('old.thing'), on('me.todo'), on('movies.film', false)],
    },
  ])('$does and saves every entry it was given, in its place', async ({ act, first }) => {
    const saved: PlusAction[][] = [];
    stubApi({
      'GET /modules': () => moduleList({ modules: [mealsOff] }),
      'GET /plus': () => ({ actions: held }),
      'PUT /plus': ({ body }) => {
        saved.push(body.actions);
        return body;
      },
    });
    renderUi(<AdminPage />, { route: '/plus', surface: 'admin' });
    expect(await screen.findByRole('switch', { name: 'Movie' })).toBeChecked();
    expect(screen.queryByRole('switch', { name: 'Dinner' })).not.toBeInTheDocument();
    expect(screen.getByRole('switch', { name: 'Workout' })).not.toBeChecked();
    await act();
    await expect.poll(() => saved.length).toBe(1);
    const body = saved[0] ?? [];
    expect(body.slice(0, 4)).toEqual(first);
    expect(body.map((entry) => entry.id)).toEqual(
      expect.arrayContaining(['calendar.event', 'chores.job', 'goals.goal', 'fitness.workout']),
    );
    expect(new Set(body.map((entry) => entry.id)).size).toBe(body.length);
  });
});
