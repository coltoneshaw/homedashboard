import { IconPlus } from '@tabler/icons-react';
import { describe, expect, it } from 'vitest';
import type { PlusAction } from '@/lib/wire';
import { plusAction } from '@/test/wireFixtures';
import type { AddAction } from './addAction';
import { fullPlusList, movedPlusList, orderedAdds, switchedPlusList } from './plusOrder';

const action = (id: string, rank: number, isOffAtFirst?: boolean): AddAction => ({
  id,
  label: id,
  icon: IconPlus,
  sheet: id,
  who: 'anyone',
  rank,
  ...(isOffAtFirst !== undefined && { isOffAtFirst }),
});
const adds = [action('me.todo', 1), action('movies.film', 2), action('fitness.workout', 3, true)];
const on = (id: string, isOn = true): PlusAction => plusAction({ id, on: isOn });

describe('the plus list', () => {
  it.each<{ about: string; held: PlusAction[]; offered: string[] }>([
    { about: 'empty is the default order', held: [], offered: ['me.todo', 'movies.film'] },
    {
      about: "the household's order first, the rest after",
      held: [on('movies.film')],
      offered: ['movies.film', 'me.todo'],
    },
    {
      about: 'an id this build does not know is left out',
      held: [on('old.thing'), on('me.todo')],
      offered: ['me.todo', 'movies.film'],
    },
    {
      about: 'off is left out, and on brings in what starts off',
      held: [on('me.todo', false), on('fitness.workout')],
      offered: ['fitness.workout', 'movies.film'],
    },
  ])('offers in order: $about', ({ held, offered }) => {
    expect(orderedAdds(held, adds).map((each) => each.id)).toEqual(offered);
  });

  it('a parent edits the whole list: what the screen does not draw stays in its place', () => {
    const held = [on('meals.dinner'), on('me.todo'), on('old.thing', false), on('movies.film')];
    const list = fullPlusList(held, adds);
    expect(list).toEqual([...held, on('fitness.workout', false)]);
    const drawn = new Set(adds.map((each) => each.id));
    expect(movedPlusList(list, drawn, 'movies.film', -1)).toEqual([
      on('meals.dinner'),
      on('movies.film'),
      on('old.thing', false),
      on('me.todo'),
      on('fitness.workout', false),
    ]);
    expect(movedPlusList(list, drawn, 'me.todo', -1)).toEqual(list);
    expect(switchedPlusList(list, 'movies.film', false)).toEqual([
      ...held.slice(0, 3),
      on('movies.film', false),
      on('fitness.workout', false),
    ]);
  });
});
