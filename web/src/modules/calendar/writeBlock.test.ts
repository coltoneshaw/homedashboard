import { describe, expect, it } from 'vitest';
import { calendarFeed } from '@/test/wireFixtures';
import { blockOf, blocksOf } from './writeBlock';

const feed = (writeBlock: unknown, canWrite = false) =>
  Object.assign(calendarFeed({ canWrite }), { writeBlock });

describe('why a calendar cannot be added to', () => {
  it.each([
    { given: 'readOnlyGrant', block: 'readOnlyGrant' },
    { given: 'readOnlyCalendar', block: 'readOnlyCalendar' },
    { given: 'notShown', block: 'notShown' },
    { given: 'private', block: 'private' },
    { given: 'notConnected', block: 'notConnected' },
    { given: 'somethingNew', block: undefined },
    { given: undefined, block: undefined },
  ])('reads $given as $block', ({ given, block }) => {
    expect(blockOf(feed(given))).toBe(block);
  });

  it('says nothing for a feed the server did not mark', () => {
    expect(blockOf(calendarFeed({ canWrite: false }))).toBeUndefined();
  });

  it('lists each reason once, in order, and none for a writable feed', () => {
    expect(
      blocksOf([
        feed('notConnected'),
        feed('private'),
        feed('readOnlyGrant'),
        feed('private'),
        feed('notShown', true),
      ]),
    ).toEqual(['readOnlyGrant', 'private', 'notConnected']);
  });
});
