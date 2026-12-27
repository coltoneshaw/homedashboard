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

const first = (one: string, two: string) => [
  'fitness.next:1 2x2',
  'fitness.log:1 2x2',
  `${one} 2x1`,
  `${two} 2x1`,
];
describe('the starting Fitness board', () => {
  it.each([
    {
      name: 'four lifts: the two lifted most lately',
      lifts: four,
      tiles: first('fitness.lift:1:Bench press', 'fitness.lift:1:Row'),
    },
    {
      name: 'one lift: Week beside it',
      lifts: [lift(1, 'Squat', '2026-12-14')],
      tiles: first('fitness.lift:1:Squat', 'fitness.week:1'),
    },
    {
      name: 'no lifts: Week and Done',
      lifts: [],
      tiles: first('fitness.week:1', 'fitness.done:1'),
    },
    {
      name: "another parent's lifts are not this one's",
      lifts: [lift(2, 'Curl', '2026-12-16')],
      tiles: first('fitness.week:1', 'fitness.done:1'),
    },
  ])('$name', ({ lifts, tiles }) => {
    const board = startBoard(fitnessWeek({ people: [fitnessPerson()] }), lifts);
    expect(board.map((tile) => `${tile.id} ${tile.size}`)).toEqual(tiles);
    // Two 2x2 and two half rows, 12 cells: whole rows at six columns and at four.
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
