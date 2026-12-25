import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule, renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import type { FitnessWeek } from '@/lib/wire';
import { fitnessPerson, fitnessWeek } from './fitnessFixtures';
import { DoneTile } from './FitnessTiles';
import { fitnessModule } from './module';

type Who = 'parent' | 'kid' | 'wall';

function draw(week: FitnessWeek, who: Who = 'parent') {
  return renderModule(fitnessModule, {
    at: '/fitness',
    who,
    api: { 'GET /fitness/week': () => week },
  });
}

const twoParents = fitnessWeek({
  people: [fitnessPerson(), fitnessPerson({ personId: 2, done: 1, isOnPace: false, days: [] })],
});

describe('FitnessPage', () => {
  it('draws each parent the server sent: score, pace, week and log', async () => {
    draw(twoParents);
    expect(await screen.findAllByRole('heading', { name: 'Done' })).toHaveLength(2);
    expect(screen.getAllByText('Alex').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Jo').length).toBeGreaterThan(0);
    expect(screen.getAllByText('On pace').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Behind').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Last week').length).toBeGreaterThan(0);
    expect(screen.getAllByText('5 of 5').length).toBeGreaterThan(0);
    expect(screen.getAllByRole('listitem', { name: 'Tuesday: run done' }).length).toBeGreaterThan(
      0,
    );
    expect(
      screen.getAllByRole('listitem', { name: 'Wednesday, today: lift planned' }).length,
    ).toBeGreaterThan(0);
    expect(screen.getAllByText('Workout A').length).toBeGreaterThan(0);
    expect(screen.getAllByText('3.20 mi · 28:36 · 8:56 /mi').length).toBeGreaterThan(0);
  });

  it.each<[string, Who]>([
    ['a kid', 'kid'],
    ['the wall with nobody signed in', 'wall'],
  ])('gives %s the quiet tile and nothing of anyone', async (_name, who) => {
    draw(fitnessWeek({ people: [], isKept: true }), who);
    expect(await screen.findByRole('button', { name: 'More for parents · PIN' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Fitness is for the parents' })).toBeVisible();
    expect(screen.queryByText('Alex')).toBeNull();
    expect(screen.queryByText('On pace')).toBeNull();
    expect(screen.queryByRole('list', { name: 'This week' })).toBeNull();
  });

  it.each([
    {
      name: 'a rest week',
      person: fitnessPerson({ plan: [], planned: 0, done: 0, isRestWeek: true, days: [] }),
      shows: ['Rest week', 'No plan yet', 'Nothing yet this week'],
      hides: ['On pace', 'Behind'],
    },
    {
      name: 'a week behind',
      person: fitnessPerson({ isOnPace: false }),
      shows: ['Behind'],
      hides: ['On pace'],
    },
  ])('draws $name as sent', async ({ person, shows, hides }) => {
    draw(fitnessWeek({ people: [person] }));
    for (const words of shows) {
      const found = await screen.findAllByText(words);
      expect(found[0]).toBeVisible();
    }
    for (const words of hides) expect(screen.queryByText(words)).toBeNull();
  });

  it('says nobody keeps workouts when the server sends nobody and keeps nothing', async () => {
    draw(fitnessWeek({ people: [], isKept: false }));
    expect(await screen.findByText('Nobody keeps workouts')).toBeVisible();
    expect(screen.queryByRole('button', { name: 'More for parents · PIN' })).toBeNull();
  });

  it.each([
    { name: 'kept', isKept: true, shows: 'More for parents · PIN' },
    { name: 'not kept', isKept: false, shows: 'Not shown here' },
  ])(
    'draws a tile placed for a parent not sent ($name) without them',
    async ({ isKept, shows }) => {
      stubApi({
        'GET /people': () => personList(),
        'GET /fitness/week': () =>
          fitnessWeek({ people: [fitnessPerson({ personId: 1 })], isKept }),
      });
      renderUi(<DoneTile settings={{ personId: 2 }} size="1x1" />);
      expect(await screen.findByText(shows)).toBeVisible();
      expect(screen.queryByText('Jo')).toBeNull();
      expect(screen.queryByText('Alex')).toBeNull();
      expect(screen.queryByText('On pace')).toBeNull();
      expect(screen.queryByText(/of 5/)).toBeNull();
    },
  );

  it.each([
    { who: 'parent' as const, count: 2 },
    { who: 'kid' as const, count: 0 },
  ])('gives $who $count ways to log on the log tile', async ({ who, count }) => {
    draw(fitnessWeek(), who);
    const named = await screen.findAllByText('Workout A');
    expect(named.length).toBeGreaterThan(0);
    expect(screen.queryAllByRole('button', { name: /^Add (lift|run)$/ })).toHaveLength(count);
  });
});
