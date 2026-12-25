import { describe, expect, it } from 'vitest';
import type { FitnessStrength } from '@/lib/wire';
import { fitnessPerson, fitnessStrength, fitnessWeek } from './fitnessFixtures';
import { startBoard } from './startBoard';

const lift = (personId: number, name: string, lastDay: string): FitnessStrength =>
  fitnessStrength({ personId, lift: name, lastDay });

const cellsOf = (size: string): number =>
  size.split('x').reduce((cells, side) => cells * Number(side), 1);

const four = [
  lift(1, 'Squat', '2026-12-14'),
  lift(1, 'Bench press', '2026-12-16'),
  lift(1, 'Deadlift', '2026-12-10'),
  lift(1, 'Row', '2026-12-15'),
];

describe('the starting Fitness board', () => {
  it.each([
    {
      name: 'four lifts: Next, the three lifted most lately, then the log',
      lifts: four,
      tiles: [
        'fitness.next:1 2x2',
        'fitness.lift:1:Bench press 2x1',
        'fitness.lift:1:Row 2x1',
        'fitness.lift:1:Squat 2x1',
        'fitness.log:1 2x1',
      ],
    },
    {
      name: 'three lifts: no filler',
      lifts: four.slice(0, 3),
      tiles: [
        'fitness.next:1 2x2',
        'fitness.lift:1:Bench press 2x1',
        'fitness.lift:1:Squat 2x1',
        'fitness.lift:1:Deadlift 2x1',
        'fitness.log:1 2x1',
      ],
    },
    {
      name: 'two lifts: Week takes the third place',
      lifts: four.slice(0, 2),
      tiles: [
        'fitness.next:1 2x2',
        'fitness.lift:1:Bench press 2x1',
        'fitness.lift:1:Squat 2x1',
        'fitness.week:1 2x1',
        'fitness.log:1 2x1',
      ],
    },
    {
      name: 'one lift: Week and Done take the places of the others',
      lifts: [lift(1, 'Squat', '2026-12-14')],
      tiles: [
        'fitness.next:1 2x2',
        'fitness.lift:1:Squat 2x1',
        'fitness.week:1 2x1',
        'fitness.done:1 2x1',
        'fitness.log:1 2x1',
      ],
    },
    {
      name: 'no lifts: Week, Done and the Lifts bars',
      lifts: [],
      tiles: [
        'fitness.next:1 2x2',
        'fitness.week:1 2x1',
        'fitness.done:1 2x1',
        'fitness.lifts:1 2x1',
        'fitness.log:1 2x1',
      ],
    },
    {
      name: "another parent's lifts are not this one's",
      lifts: [lift(2, 'Curl', '2026-12-16')],
      tiles: [
        'fitness.next:1 2x2',
        'fitness.week:1 2x1',
        'fitness.done:1 2x1',
        'fitness.lifts:1 2x1',
        'fitness.log:1 2x1',
      ],
    },
  ])('$name', ({ lifts, tiles }) => {
    const board = startBoard(fitnessWeek({ people: [fitnessPerson()] }), lifts);
    expect(board.map((tile) => `${tile.id} ${tile.size}`)).toEqual(tiles);
    // A parent's block is one 2x2 and four half rows: 12 cells, whole rows at
    // six columns and at four, so the board has no hole.
    expect(board.map((tile) => tile.size)).toEqual(['2x2', '2x1', '2x1', '2x1', '2x1']);
    expect(board.reduce((cells, tile) => cells + cellsOf(tile.size), 0)).toBe(12);
  });

  it('gives every parent sent the same block, in order', () => {
    const board = startBoard(
      fitnessWeek({ people: [fitnessPerson(), fitnessPerson({ personId: 2 })] }),
      [],
    );
    expect(board.filter((tile) => tile.widget === 'fitness.next').map((tile) => tile.id)).toEqual([
      'fitness.next:1',
      'fitness.next:2',
    ]);
  });

  it('starts a reader sent nobody with the one tile', () => {
    expect(
      startBoard(fitnessWeek({ people: [] }), four).map((tile) => `${tile.id} ${tile.size}`),
    ).toEqual(['fitness.people 6x2']);
  });
});
