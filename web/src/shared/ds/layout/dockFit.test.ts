import { describe, expect, it } from 'vitest';
import { areFacesTouching, fitLinks, wordsFor } from './dockFit';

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

// Four faces, each 48 wide with a count hanging 8 past its right edge, spread over `room`.
function faceBoxes(room: number, count = 4) {
  const pitch = room / count;
  return Array.from({ length: count }, (_, index) => ({
    left: index * pitch,
    right: index * pitch + 56,
  }));
}

describe('areFacesTouching', () => {
  it.each([
    { when: 'signed out at 320', room: 200, touch: true },
    { when: 'signed out at 360', room: 216, touch: true },
    { when: 'a kid at 390', room: 220, touch: true },
    { when: 'a kid at 430', room: 260, touch: false },
    { when: 'all the room there is', room: 400, touch: false },
  ])('$when', ({ room, touch }) => {
    expect(areFacesTouching(faceBoxes(room), 2)).toBe(touch);
  });

  it('leaves one face and none alone', () => {
    expect(areFacesTouching(faceBoxes(100, 1), 2)).toBe(false);
    expect(areFacesTouching([], 2)).toBe(false);
  });
});

describe('wordsFor', () => {
  // Four links: icons are 40 wide, words add 30, 10 between them.
  const quiet = [40, 40, 40, 40];
  const full = [70, 70, 70, 70];
  const all = [0, 1, 2, 3];
  it.each([
    { when: 'no room over: all stay icons', room: 190, active: 0, words: [] },
    { when: 'room for one: the page shown first', room: 220, active: 2, words: [2] },
    { when: 'room for two: the page, then the first', room: 250, active: 2, words: [2, 0] },
    { when: 'room for all', room: 310, active: 1, words: [1, 0, 2, 3] },
    { when: 'a page not in the row: from the start', room: 220, active: -1, words: [0] },
    { when: 'no room at all', room: 0, active: 1, words: [] },
    { when: 'less than none', room: -50, active: 1, words: [] },
  ])('$when', ({ room, active, words }) => {
    expect(wordsFor(full, quiet, all, room, 10, active)).toEqual(words);
  });

  it.each([
    {
      when: 'no links',
      widths: { full: [], quiet: [] },
      shown: [],
      room: 400,
      active: 0,
      words: [],
    },
    {
      when: 'one link with room',
      widths: { full: [70], quiet: [40] },
      shown: [0],
      room: 70,
      active: 0,
      words: [0],
    },
    {
      when: 'one link with room for its icon only',
      widths: { full: [70], quiet: [40] },
      shown: [0],
      room: 60,
      active: 0,
      words: [],
    },
    {
      when: 'the page shown is under More: the row goes in order',
      widths: { full, quiet },
      shown: [1, 3],
      room: 120,
      active: 2,
      words: [1],
    },
    {
      when: 'a long name on the page shown takes the room, though a short word after it would fit',
      widths: { full: [70, 70, 140, 70], quiet: [40, 40, 40, 40] },
      shown: all,
      room: 250,
      active: 2,
      words: [],
    },
    {
      when: 'a very long name that no room covers',
      widths: { full: [70, 70, 500, 70], quiet: [40, 40, 40, 40] },
      shown: all,
      room: 400,
      active: 2,
      words: [],
    },
    {
      when: 'a long name after a short one: the short word comes first, then it stops',
      widths: { full: [70, 140, 70, 70], quiet: [40, 40, 40, 40] },
      shown: all,
      room: 250,
      active: 0,
      words: [0],
    },
    {
      when: 'every word fits with room to spare',
      widths: { full, quiet },
      shown: all,
      room: 1000,
      active: 3,
      words: [3, 0, 1, 2],
    },
  ])('$when', ({ widths, shown, room, active, words }) => {
    expect(wordsFor(widths.full, widths.quiet, shown, room, 10, active)).toEqual(words);
  });
});
