import { describe, expect, it } from 'vitest';
import { goalCan } from '@/test/wireFixtures';
import { shouldShowGoalEdits } from './goalEdits';

// `parentButtons` is what useShouldShowParentButtons answers for each reader
// (its own table is in shared/board): a parent and a wall, locked or not, yes; a kid no.

describe("who sees a goal's Edit and End", () => {
  it.each([
    { who: 'a parent', parentButtons: true, canManage: true, shows: true },
    { who: 'a parent', parentButtons: true, canManage: false, shows: true },
    { who: 'a kid', parentButtons: false, canManage: false, shows: false },
    { who: 'a kid', parentButtons: false, canManage: true, shows: true },
    { who: 'a bare wall', parentButtons: true, canManage: false, shows: true },
    { who: 'a bare wall', parentButtons: true, canManage: true, shows: true },
    { who: 'a locked wall', parentButtons: true, canManage: false, shows: true },
    { who: 'a locked wall', parentButtons: true, canManage: true, shows: true },
  ])('$who, canManage $canManage: $shows', ({ parentButtons, canManage, shows }) => {
    expect(shouldShowGoalEdits(goalCan({ canManage, canLogByHand: false }), parentButtons)).toBe(
      shows,
    );
  });
});
