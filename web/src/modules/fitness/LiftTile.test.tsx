import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { fitnessRecent, fitnessStrengthList, personList } from '@/test/wireFixtures';
import { fitnessPerson, fitnessStrength, fitnessWeek } from './fitnessFixtures';
import { LiftTile } from './LiftTile';
import { liftWidget } from './widgets';

const squat = fitnessStrength({
  lift: 'Squat',
  lastTenths: 2450,
  bestTenths: 2450,
  nextTenths: 2500,
  lastDay: '2026-12-14',
  recent: [
    fitnessRecent({ day: '2026-11-30', topTenths: 2250 }),
    fitnessRecent({ day: '2026-12-02', topTenths: 2300 }),
    fitnessRecent({ day: '2026-12-07', topTenths: 2350 }),
    fitnessRecent({ day: '2026-12-09', topTenths: 2400 }),
    fitnessRecent({ day: '2026-12-14', topTenths: 2450 }),
  ],
});

function draw({ personId = 1, lift = 'Squat', sent = [1], isKept = false, lifts = [squat] }) {
  stubApi({
    'GET /people': () => personList(),
    'GET /fitness/week': () =>
      fitnessWeek({ people: sent.map((id) => fitnessPerson({ personId: id })), isKept }),
    'GET /fitness/strength': () => fitnessStrengthList({ lifts, isKept }),
  });
  renderUi(<LiftTile settings={{ personId, lift }} size="2x1" />);
}

describe('LiftTile', () => {
  it('draws the load today with its step, the bar and the line of sessions', async () => {
    draw({});
    expect(await screen.findByText('250')).toBeVisible();
    expect(screen.getByText('+5')).toBeVisible();
    expect(
      screen.getByRole('img', { name: 'Each side 45, 45, 10 and 2.5 lb on a 45 lb bar' }),
    ).toBeVisible();
    expect(
      screen.getByRole('img', { name: 'Squat: 5 times, from 225 lb to 245 lb, next 250 lb' }),
    ).toBeVisible();
  });

  it.each([
    { name: 'the same weight again', next: 2450, step: false },
    { name: 'a step', next: 2500, step: true },
  ])('writes a step only when the next weight is more ($name)', async ({ next, step }) => {
    draw({ lifts: [{ ...squat, nextTenths: next }] });
    expect(await screen.findByText(String(next / 10))).toBeVisible();
    expect(screen.queryByText('+5') !== null).toBe(step);
  });

  it("writes the server's step, not the difference", async () => {
    draw({ lifts: [{ ...squat, nextTenths: 2550, stepTenths: 100 }] });
    expect(await screen.findByText('+10')).toBeVisible();
  });

  it.each([
    {
      name: 'the bar alone',
      lift: { nextTenths: 450, lastTenths: 450, platesPerSideHundredths: [] },
      bar: 'The bar alone, 45 lb',
    },
    {
      name: 'lighter than the bar',
      lift: { nextTenths: 300, lastTenths: 300, platesPerSideHundredths: [] },
      bar: null,
      words: 'Lighter than the bar',
    },
    {
      name: 'a dumbbell',
      lift: { equipment: 'dumbbell' as const, barTenth: undefined, platesPerSideHundredths: [] },
      bar: null,
      words: 'lb each',
    },
    {
      name: 'a weight the plates cannot make',
      lift: { nextTenths: 2510, platesPerSideHundredths: [] },
      bar: null,
    },
    {
      name: 'kilograms',
      lift: {
        unit: 'kg' as const,
        barTenth: 200,
        nextTenths: 625,
        lastTenths: 600,
        platesPerSideHundredths: [2000, 125],
      },
      bar: 'Each side 20 and 1.25 kg on a 20 kg bar',
    },
  ])('draws the bar only when the server loaded one: $name', async ({ lift, bar, words }) => {
    const { barTenth, ...rest } = { barTenth: 450 as number | undefined, ...lift };
    draw({ lifts: [{ ...squat, ...rest, ...(barTenth !== undefined && { barTenth }) }] });
    expect(await screen.findByText(String({ ...squat, ...rest }.nextTenths / 10))).toBeVisible();
    if (bar) expect(screen.getByRole('img', { name: bar })).toBeVisible();
    else expect(screen.queryByRole('img', { name: /bar/ })).toBeNull();
    if (words) expect(screen.getByText(words)).toBeVisible();
    expect(screen.queryByText(/Each dumbbell/)).toBeNull();
  });

  it('writes the unit the server says', async () => {
    draw({
      lifts: [
        {
          ...squat,
          unit: 'kg',
          recent: [fitnessRecent({ day: '2026-12-14', topTenths: 600 })],
          nextTenths: 625,
          lastTenths: 600,
          barTenth: 200,
          platesPerSideHundredths: [2000, 125],
        },
      ],
    });
    expect(
      await screen.findByRole('img', { name: 'Squat: 60 kg once, next 62.5 kg' }),
    ).toBeVisible();
    expect(screen.getAllByText('62.5 kg')[0]).toBeVisible();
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

describe('the gallery card of one lift', () => {
  it.each(['Plank', 'Squat', 'Deadlift', 'Bench press'])(
    'draws %s, the lift it is named for',
    (lift) => {
      renderUi(
        <>
          {liftWidget.renderPreview?.({
            id: `fitness.lift:1:${lift}`,
            widget: liftWidget.id,
            size: '2x1',
            settings: { personId: 1, lift },
          })}
        </>,
      );
      expect(screen.getByText(lift)).toBeVisible();
    },
  );
});
