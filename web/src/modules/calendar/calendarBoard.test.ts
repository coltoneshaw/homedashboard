import { describe, expect, it } from 'vitest';
import { calendarBoard } from './calendarBoard';

const cellsOf = (size: string): number =>
  size.split('x').reduce((cells, side) => cells * Number(side), 1);

describe('the Calendar start board', () => {
  it('fills whole rows at six columns, so there is no hole', () => {
    const cells = calendarBoard.defaults.reduce((sum, tile) => sum + cellsOf(tile.size), 0);
    expect(cells % 6).toBe(0);
  });
});
