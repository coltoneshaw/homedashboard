import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { FitnessNext } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  fitnessComing,
  fitnessNext,
  fitnessNextLift,
  moduleSettings,
  personList,
  session,
} from '@/test/wireFixtures';
import type { TileSize } from '@/shared/ds';
import { fitnessPerson, fitnessWeek, fitnessWorkout } from './fitnessFixtures';
import { NextTile } from './NextTile';

const lift: FitnessNext = fitnessNext({
  personId: 1,
  day: '2026-12-16',
  kind: 'lift',
  isPlanned: true,
  regularId: 2,
  name: 'Workout B',
  lifts: [
    fitnessNextLift({
      exercise: 'Squat',
      sets: 5,
      reps: 5,
      tenths: 2500,
      stepTenths: 50,
      lastTenths: 2450,
      lastDay: '2026-12-14',
      isAsPlanned: true,
      warmups: 0,
    }),
    fitnessNextLift({
      exercise: 'Deadlift',
      sets: 1,
      reps: 5,
      tenths: 3150,
      stepTenths: 100,
      isAsPlanned: false,
      warmups: 0,
    }),
  ],
});

const run: FitnessNext = fitnessNext({
  personId: 1,
  day: '2026-12-17',
  kind: 'run',
  isPlanned: true,
  plannedHundredthMiles: 300,
  lifts: [],
  last: fitnessWorkout({
    id: 9,
    day: '2026-12-10',
    hundredthMiles: 304,
    seconds: 1645,
    paceSeconds: 541,
  }),
});

function draw({
  personId = 1,
  sent = [1],
  isKept = false,
  size = '2x2' as TileSize,
  person = fitnessPerson(),
  settings = {} as Record<string, unknown>,
}) {
  const asked: string[] = [];
  stubApi({
    'GET /session': () => session({ serverTime: '2026-12-16T16:00:00Z' }),
    'GET /people': () => personList(),
    'GET /modules/{id}/settings': () => moduleSettings({ settings }),
    'GET /fitness/week': () =>
      fitnessWeek({ people: sent.map((id) => ({ ...person, personId: id })), isKept }),
    'GET /fitness/next': ({ query }) => {
      asked.push('next');
      return query.get('kind') === 'lift' ? lift : run;
    },
    'GET /fitness/coming': () => {
      asked.push('coming');
      return fitnessComing({
        personId,
        sessions: [lift, run, { ...run, day: '2026-12-21', name: 'Long run' }],
      });
    },
  });
  renderUi(<NextTile settings={{ personId }} size={size} />);
  return asked;
}

describe('NextTile', () => {
  it("lists the coming sessions from the top: today's lift in full, then each later one", async () => {
    draw({});
    expect(await screen.findByRole('heading', { name: 'Today: Workout B' })).toBeVisible();
    const rows = within(screen.getByRole('list', { name: 'Lifts' })).getAllByRole('listitem');
    expect(rows.map((row) => row.textContent)).toEqual([
      'Squat 5 x 5last 245 pounds245next 250 pounds, up 5250 +5',
      'Deadlift 1 x 5last: newNewnext 315 pounds315',
    ]);
    expect(await screen.findByText('Tomorrow: Run')).toBeVisible();
    const coming = within(screen.getByRole('list', { name: 'Coming up' }));
    const sessions = coming
      .getAllByRole('listitem')
      .filter((row) => row.closest('[aria-label="Coming up"]') === row.parentElement);
    expect(sessions[0]).toHaveTextContent(/^Today: Workout B/);
    expect(sessions[1]).toHaveTextContent(
      'Tomorrow: RunLast Thu, Dec 10: 3.04 mi · 27:25 · 9:01 /mi',
    );
  });

  it.each([
    { name: 'nothing saved', settings: {}, unit: 'lb', heard: 'pounds' },
    { name: 'kilograms', settings: { weightUnit: 'kg' }, unit: 'kg', heard: 'kilograms' },
  ])("writes the household's unit from its settings: $name", async ({ settings, unit, heard }) => {
    draw({ settings });
    expect(await screen.findByText(`Last ${unit}`)).toBeVisible();
    expect(screen.getByText(`Next ${unit}`)).toBeVisible();
    const rows = within(screen.getByRole('list', { name: 'Lifts' })).getAllByRole('listitem');
    expect(rows[0]).toHaveTextContent(`last 245 ${heard}`);
  });

  it.each([
    { size: '2x2' as const, heading: 'Today: Workout B', calls: ['coming'] },
    { size: '2x1' as const, heading: 'Today: Workout B', calls: ['next'] },
  ])('asks the server once at $size', async ({ size, heading, calls }) => {
    const asked = draw({ size });
    expect(await screen.findByRole('heading', { name: heading })).toBeVisible();
    expect(asked).toEqual(calls);
  });

  it('leaves the later session off the short tile', async () => {
    draw({ size: '2x1' });
    expect(await screen.findByRole('heading', { name: 'Today: Workout B' })).toBeVisible();
    expect(screen.queryByText(/^Tomorrow/)).toBeNull();
  });

  it('draws a run with its distance and the last time', async () => {
    const person = fitnessPerson();
    const days = person.days.map((day) => (day.isToday ? { ...day, planned: [] } : day));
    draw({ person: { ...person, days }, size: '2x1' });
    expect(await screen.findByRole('heading', { name: 'Tomorrow: Run' })).toBeVisible();
    expect(screen.getByText('3.00 mi planned')).toBeVisible();
    expect(screen.getByText('Last Thu, Dec 10: 3.04 mi · 27:25 · 9:01 /mi')).toBeVisible();
  });

  it('says so when nothing is planned', async () => {
    const person = fitnessPerson();
    draw({
      person: { ...person, plan: [], days: person.days.map((day) => ({ ...day, planned: [] })) },
    });
    expect(await screen.findByText('Nothing planned')).toBeVisible();
  });

  it.each([
    { name: 'kept', isKept: true, shows: 'More for parents · PIN' },
    { name: 'not kept', isKept: false, shows: 'Not shown here' },
  ])('draws a tile for a parent not sent ($name) without them', async ({ isKept, shows }) => {
    draw({ personId: 2, sent: [1], isKept });
    expect(await screen.findByText(shows)).toBeVisible();
    expect(screen.queryByText('Jo')).toBeNull();
    expect(screen.queryByRole('heading', { name: /Workout B/ })).toBeNull();
  });
});
