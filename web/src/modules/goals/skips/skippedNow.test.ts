import { describe, expect, it } from 'vitest';
import { goal, goalDetail, goalSkip } from '@/test/wireFixtures';
import { skippedNow } from './skippedNow';

const TODAY = '2026-12-14';
const THIS_WEEK = { fromOn: '2026-12-14', toOn: '2026-12-20' };
const LAST_WEEK = { fromOn: '2026-12-07', toOn: '2026-12-13' };

function detail(tracking: 'shared' | 'each', skips: ReturnType<typeof goalSkip>[]) {
  return goalDetail({ ...goal({ tracking, ownerIds: [1, 2] }), skips });
}

describe('skippedNow', () => {
  it.each([
    { name: 'no skips', tracking: 'shared', skips: [], isAll: false, who: [] },
    { name: 'last week skipped', tracking: 'shared', skips: [LAST_WEEK], isAll: false, who: [] },
    { name: 'this week, shared', tracking: 'shared', skips: [THIS_WEEK], isAll: true, who: [] },
    {
      name: 'this week, one each, for everyone',
      tracking: 'each',
      skips: [THIS_WEEK],
      isAll: true,
      who: [],
    },
    {
      name: 'one of two',
      tracking: 'each',
      skips: [{ ...THIS_WEEK, personId: 1 }],
      isAll: false,
      who: [1],
    },
    {
      name: 'both of two',
      tracking: 'each',
      skips: [
        { ...THIS_WEEK, personId: 1 },
        { ...THIS_WEEK, personId: 2 },
      ],
      isAll: true,
      who: [1, 2],
    },
    {
      name: 'a paused gap',
      tracking: 'shared',
      skips: [{ ...THIS_WEEK, kind: 'paused' }],
      isAll: false,
      who: [],
    },
  ] as const)('$name', ({ tracking, skips, isAll, who }) => {
    const found = skippedNow(
      detail(
        tracking,
        skips.map((each, index) => goalSkip({ id: index + 1, ...each })),
      ),
      TODAY,
    );
    expect(found.isAll).toBe(isAll);
    expect(found.personIds).toEqual(who);
  });
});
