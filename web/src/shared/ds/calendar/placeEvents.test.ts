import { describe, expect, it } from 'vitest';
import { placeOf } from './placeEvents';

const at = (id: string, start: number, end: number) => ({ id, title: id, start, end });
const hour = (h: number) => h * 60;

describe('events side by side', () => {
  it.each([
    {
      name: 'two apart',
      events: [at('A', hour(9), hour(10)), at('B', hour(11), hour(12))],
      places: { A: [100, 0], B: [100, 0] },
    },
    {
      name: 'two that overlap',
      events: [at('A', hour(9), hour(10)), at('B', hour(9) + 30, hour(10) + 30)],
      places: { A: [50, 0], B: [50, 50] },
    },
    {
      name: 'three at one hour',
      events: [at('A', hour(9), hour(10)), at('B', hour(9), hour(10)), at('C', hour(9), hour(10))],
      places: { A: [100 / 3, 0], B: [100 / 3, 100 / 3], C: [100 / 3, 200 / 3] },
    },
    {
      name: 'a chain where the first and last do not meet',
      events: [
        at('A', hour(9), hour(10)),
        at('B', hour(9) + 30, hour(10) + 30),
        at('C', hour(10), hour(11)),
      ],
      places: { A: [50, 0], B: [50, 50], C: [50, 0] },
    },
  ])('$name: width and offset', ({ events, places }) => {
    const want = new Map(Object.entries(places));
    const placed = placeOf(events);
    expect(placed).toHaveLength(events.length);
    for (const { event, width, offset } of placed) {
      const [wantWidth = NaN, wantOffset = NaN] = want.get(event.id) ?? [];
      expect(width).toBeCloseTo(wantWidth);
      expect(offset).toBeCloseTo(wantOffset);
    }
  });
});
