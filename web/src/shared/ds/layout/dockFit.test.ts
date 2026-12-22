import { describe, expect, it } from 'vitest';
import { fitLinks } from './dockFit';

describe('fitLinks', () => {
  it.each([
    { when: 'everything fits', widths: [100, 100, 100], room: 320, active: 0, shown: [0, 1, 2] },
    {
      when: 'the last one does not fit',
      widths: [100, 100, 100],
      room: 250,
      active: 1,
      shown: [0, 1],
    },
    {
      when: 'this page is past the room',
      widths: [100, 100, 100],
      room: 210,
      active: 2,
      shown: [0, 2],
    },
    { when: 'only this page fits', widths: [100, 100, 100], room: 150, active: 2, shown: [2] },
    { when: 'nothing fits', widths: [100, 100], room: 50, active: 1, shown: [] },
    { when: 'no page is shown', widths: [100, 100, 100], room: 210, active: -1, shown: [0, 1] },
    { when: 'no links', widths: [], room: 500, active: -1, shown: [] },
  ])('$when', ({ widths, room, active, shown }) => {
    expect(fitLinks(widths, room, 10, active)).toEqual(shown);
  });
});
