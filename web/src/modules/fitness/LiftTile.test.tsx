import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import { fitnessPerson, fitnessStrength, fitnessWeek } from './fitnessFixtures';
import { LiftTile } from './LiftTile';

const squat = fitnessStrength({
  lift: 'Squat',
  lastTenthPounds: 2450,
  bestTenthPounds: 2450,
  nextTenthPounds: 2500,
  lastDay: '2026-12-14',
  recent: [
    { day: '2026-11-30', topTenthPounds: 2250 },
    { day: '2026-12-02', topTenthPounds: 2300 },
    { day: '2026-12-07', topTenthPounds: 2350 },
    { day: '2026-12-09', topTenthPounds: 2400 },
    { day: '2026-12-14', topTenthPounds: 2450 },
  ],
});

function draw({ personId = 1, lift = 'Squat', sent = [1], isKept = false, lifts = [squat] }) {
  stubApi({
    'GET /people': () => personList(),
    'GET /fitness/week': () =>
      fitnessWeek({ people: sent.map((id) => fitnessPerson({ personId: id })), isKept }),
    'GET /fitness/strength': () => ({ lifts, isKept }),
  });
  renderUi(<LiftTile settings={{ personId, lift }} size="2x1" />);
}

describe('LiftTile', () => {
  it('draws the last weight, the next one with its step, the best and the bars', async () => {
    draw({});
    expect(await screen.findByText('Best 245 lb')).toBeVisible();
    expect(screen.getByText('+5')).toBeVisible();
    expect(
      screen.getByRole('img', { name: 'Squat, last five: 225, 230, 235, 240, 245 pounds' }),
    ).toBeVisible();
  });

  it.each([
    { name: 'the same weight again', next: 2450, step: false },
    { name: 'a step', next: 2500, step: true },
  ])('writes a step only when the next weight is more ($name)', async ({ next, step }) => {
    draw({ lifts: [{ ...squat, nextTenthPounds: next }] });
    expect(await screen.findByText('Best 245 lb')).toBeVisible();
    expect(screen.queryByText('+5') !== null).toBe(step);
  });

  it("writes the server's step, not the difference", async () => {
    draw({ lifts: [{ ...squat, nextTenthPounds: 2550, stepTenthPounds: 100 }] });
    expect(await screen.findByText('+10')).toBeVisible();
  });

  it.each([
    { name: 'a lift not done yet', lift: 'Bench press', says: 'Not lifted yet' },
    { name: 'no lift picked', lift: '', says: 'No lift picked' },
  ])('says so for $name', async ({ lift, says }) => {
    draw({ lift });
    expect(await screen.findByText(says)).toBeVisible();
  });

  it.each([
    { name: 'kept', isKept: true, shows: 'More for parents · PIN' },
    { name: 'not kept', isKept: false, shows: 'Not shown here' },
  ])('draws a tile for a parent not sent ($name) without them', async ({ isKept, shows }) => {
    draw({ personId: 2, sent: [1], isKept });
    expect(await screen.findByText(shows)).toBeVisible();
    expect(screen.queryByText('Squat')).toBeNull();
    expect(screen.queryByRole('img')).toBeNull();
  });
});
