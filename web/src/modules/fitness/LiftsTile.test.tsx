import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { fitnessStrengthList, personList } from '@/test/wireFixtures';
import type { FitnessStrength } from '@/lib/wire';
import { fitnessPerson, fitnessStrength, fitnessWeek } from './fitnessFixtures';
import { LiftsTile } from './LiftsTile';

const lifts: FitnessStrength[] = [
  fitnessStrength({
    personId: 1,
    lift: 'Bench press',
    bestTenths: 1700,
    lastTenths: 1650,
    lastDay: '2026-12-14',
  }),
  fitnessStrength({
    personId: 1,
    lift: 'Squat',
    bestTenths: 2450,
    lastTenths: 2425,
    lastDay: '2026-12-16',
  }),
  fitnessStrength({
    personId: 2,
    lift: 'Deadlift',
    bestTenths: 3150,
    lastTenths: 3150,
    lastDay: '2026-12-15',
  }),
];

function draw({ personId = 1, sent = [1, 2], isKept = false, strength = lifts }) {
  stubApi({
    'GET /people': () => personList(),
    'GET /fitness/week': () =>
      fitnessWeek({ people: sent.map((id) => fitnessPerson({ personId: id })), isKept }),
    'GET /fitness/strength': () => fitnessStrengthList({ lifts: strength, isKept }),
  });
  renderUi(<LiftsTile settings={{ personId }} size="2x2" />);
}

describe('LiftsTile', () => {
  it("draws a parent's own lifts, latest first, with last and best", async () => {
    draw({});
    const list = await screen.findByRole('list', { name: 'Lifts' });
    const rows = within(list).getAllByRole('listitem');
    expect(rows.map((row) => row.textContent)).toEqual([
      'SquatDec 16242.5 lbBest 245',
      'Bench pressDec 14165 lbBest 170',
    ]);
    expect(screen.queryByText('Deadlift')).toBeNull();
  });

  it.each([
    { name: 'kept', isKept: true, shows: 'More for parents · PIN' },
    { name: 'not kept', isKept: false, shows: 'Not shown here' },
  ])('draws a tile for a parent not sent ($name) without them', async ({ isKept, shows }) => {
    draw({ personId: 2, sent: [1], isKept, strength: lifts.filter((lift) => lift.personId === 1) });
    expect(await screen.findByText(shows)).toBeVisible();
    expect(screen.queryByText('Jo')).toBeNull();
    expect(screen.queryByText('Deadlift')).toBeNull();
    expect(screen.queryByText('Squat')).toBeNull();
  });

  it('says so when a parent has no lifts yet', async () => {
    draw({ strength: [] });
    expect(await screen.findByText('No lifts yet')).toBeVisible();
  });
});
