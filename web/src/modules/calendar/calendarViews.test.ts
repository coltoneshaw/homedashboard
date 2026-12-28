import { describe, expect, it } from 'vitest';
import type { FamilyPerson } from '@/shared/board';
import { calendarEvent, calendarEventSource } from '@/test/wireFixtures';
import { aheadOf, monthOf, monthWeeksAround, scheduleOf } from './calendarViews';

const people: FamilyPerson[] = [
  { id: 1, name: 'Alex', color: 'blue', isKid: false, hasPin: true, left: 0 },
  { id: 2, name: 'Jo', color: 'pink', isKid: false, hasPin: true, left: 0 },
];

// The server sends a person who has left the family's calendar with no people at all:
// empty personIds, no person on its sources, and not the family's.
const inactive = calendarEvent({
  id: 'feed-9',
  title: 'Old book club',
  personIds: [],
  isFamily: false,
  sources: [calendarEventSource({ feedId: 9, feedName: 'Book club' })],
  start: '2026-12-14T23:00:00Z',
  end: '2026-12-15T00:00:00Z',
  timeLabel: '5:00 to 6:00',
});

describe('an event whose people have all left the family', () => {
  it('is in no one’s day column, and is not the family’s', () => {
    const columns = scheduleOf([inactive], people, '2026-12-14', 'America/Chicago');
    expect(columns.map((column) => column.events)).toEqual([[], []]);
  });

  it.each([
    { view: 'the week', lines: () => aheadOf([inactive], people, '2026-12-14', 'America/Chicago') },
  ])('shows on $view with no dots', ({ lines }) => {
    const [first] = lines();
    const line = first?.lines.find((each) => each.text.startsWith('Old book club'));
    expect(line).toBeDefined();
    expect(line?.colors).toEqual([]);
  });

  it('shows in the month with no dots', () => {
    const [line] = monthOf([inactive], people, 'America/Chicago');
    expect(line).toMatchObject({ text: 'Old book club', colors: [] });
  });
});

describe("a month's grid", () => {
  it.each([
    { day: '2026-12-14', from: '2026-11-30', to: '2027-01-03' },
    { day: '2027-02-10', from: '2027-02-01', to: '2027-02-28' },
    { day: '2026-11-01', from: '2026-10-26', to: '2026-12-06' },
  ])('asks for the whole weeks around $day', ({ day, from, to }) => {
    expect(monthWeeksAround(day)).toEqual({ from, to });
  });
});
