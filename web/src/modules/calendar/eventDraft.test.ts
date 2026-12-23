import { afterEach, describe, expect, it, vi } from 'vitest';
import { calendarFeed } from '@/test/wireFixtures';
import { blocksOf, keepFeed, moved, newDraft, startingFeed, writableOf } from './eventDraft';

const people = [
  { id: 1, name: 'Alex' },
  { id: 2, name: 'Jo' },
];

describe('the calendars to add to', () => {
  it.each([
    {
      what: 'named by whose they are',
      feeds: [calendarFeed({ id: 1 }), calendarFeed({ id: 2, personId: 2, name: 'jo@home' })],
      labels: ['Family', 'Jo'],
    },
    {
      what: 'with the name too when one person has two',
      feeds: [
        calendarFeed({ id: 1, personId: 1, name: 'Work' }),
        calendarFeed({ id: 2, personId: 1, name: 'Home' }),
        calendarFeed({ id: 3, personId: 2, name: 'jo@home' }),
      ],
      labels: ['Alex, Work', 'Alex, Home', 'Jo'],
    },
    {
      what: 'only those the server says Add works on',
      feeds: [
        calendarFeed({ id: 1, canWrite: false }),
        calendarFeed({ id: 2, canWrite: false, shows: 'busy' }),
        calendarFeed({ id: 4, personId: 2 }),
      ],
      labels: ['Jo'],
    },
  ])('are $what', ({ feeds, labels }) => {
    expect(writableOf(feeds, people).map((choice) => choice.label)).toEqual(labels);
  });
});

describe('the calendar the form starts on', () => {
  const choices = [{ value: '1' }, { value: '2' }];
  afterEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it.each([
    { kept: '2', starts: '2' },
    { kept: '9', starts: '1' },
    { kept: undefined, starts: '1' },
  ])('with $kept kept starts on $starts', ({ kept, starts }) => {
    if (kept !== undefined) keepFeed(kept);
    expect(startingFeed(choices)).toBe(starts);
  });

  it('starts on the first when the screen cannot keep it', () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('no storage');
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('no storage');
    });
    expect(() => {
      keepFeed('2');
    }).not.toThrow();
    expect(startingFeed(choices)).toBe('1');
  });
});

describe('moving the day', () => {
  const draft = { ...newDraft('2026-12-14', 600, '1'), endDay: '2026-12-16' };
  it.each([
    { what: 'two days on', day: '2026-12-16', endDay: '2026-12-18' },
    { what: 'a day back', day: '2026-12-13', endDay: '2026-12-15' },
    { what: 'not at all', day: '2026-12-14', endDay: '2026-12-16' },
  ])('$what moves the end day with it', ({ day, endDay }) => {
    expect(moved(draft, { ...draft, day }).endDay).toBe(endDay);
  });

  it('keeps an end day changed on its own', () => {
    expect(moved(draft, { ...draft, endDay: '2026-12-20' }).endDay).toBe('2026-12-20');
  });
});

describe('why no calendar takes an event', () => {
  it.each([
    {
      what: 'each reason once, in order',
      blocks: ['notConnected', 'private', 'readOnlyGrant', 'private'] as const,
      said: ['readOnlyGrant', 'private', 'notConnected'],
    },
    { what: 'nothing for writable calendars', blocks: [undefined, undefined] as const, said: [] },
    {
      what: 'one it does not know last, once',
      blocks: ['fromANewerServer', 'private', 'alsoNew'] as const,
      said: ['private', 'other'],
    },
    {
      what: 'every reason',
      blocks: ['private', 'notShown', 'readOnlyCalendar', 'readOnlyGrant', 'notConnected'] as const,
      said: ['readOnlyGrant', 'readOnlyCalendar', 'notShown', 'private', 'notConnected'],
    },
  ])('says $what', ({ blocks, said }) => {
    // A newer server may send a reason this screen does not know yet.
    const feeds = blocks.map((writeBlock, index) =>
      Object.assign(calendarFeed({ id: index + 1, canWrite: writeBlock === undefined }), {
        writeBlock,
      }),
    );
    expect(blocksOf(feeds)).toEqual(said);
  });
});
