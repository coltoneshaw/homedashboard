import { describe, expect, it } from 'vitest';
import { foldFor } from './headerFold';

describe('foldFor', () => {
  // A lead of 192 room (12rem) whose whole title is 300, a spare of 120
  // (the sound pill), Add goal 100, the controls 400, More 44, gaps of 12.
  const parts = { gap: 12, room: 192, whole: 300, spare: 120, actions: 100, tools: 400, more: 44 };
  it.each([
    ['a wall: everything in the row', 1400, {}, 'none'],
    ['just enough for the whole title', 956, {}, 'none'],
    ['a pixel short: the controls fold first', 955, {}, 'tools'],
    ['a phone: the action stays while the lead keeps its room', 492, {}, 'tools'],
    ['under that the action folds too', 491, {}, 'all'],
    ['what it can spare leaves the lead its room: it stays', 380, {}, 'all'],
    ['a pixel short of that: what it can spare folds too', 379, {}, 'status'],
    ['nothing to spare: nothing more to fold', 200, { spare: 0 }, 'all'],
    ['what the screen says counts: what it can spare folds sooner', 380, { says: 1 }, 'status'],
    ['nothing to fold: the title may shrink to its room', 448, { tools: 0 }, 'none'],
    ['no action, a narrow phone: the controls fold', 400, { actions: 0 }, 'tools'],
    ['not laid out yet', 0, {}, 'none'],
  ] as const)('%s', (_name, row, over, fold) => {
    expect(foldFor({ ...parts, ...over, row })).toBe(fold);
  });
});
