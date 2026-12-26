import { describe, expect, it } from 'vitest';
import { session } from '@/test/wireFixtures';
import { askAgainIn } from './useSession';

describe('askAgainIn', () => {
  it.each([
    { here: 'a PIN at the screen', who: session({ kind: 'pin' }), every: 15_000 },
    { here: 'a PIN on an away wall', who: session({ kind: 'pin', away: true }), every: 15_000 },
    { here: 'an away wall', who: session({ away: true, deviceKind: 'wall' }), every: 30_000 },
    { here: 'a wall at home', who: session({ deviceKind: 'wall' }), every: false },
    { here: 'nothing yet', who: undefined, every: false },
  ])('asks again for $here: $every', ({ who, every }) => {
    expect(askAgainIn(who)).toBe(every);
  });
});
