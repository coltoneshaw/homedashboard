import { describe, expect, it } from 'vitest';
import { parseCalendarSettings } from './calendarSettings';

describe('the calendar settings a parent saved', () => {
  it.each([
    {
      stored: undefined,
      reads: { monthView: 'calendar', leaveAlert: false, leaveMinutes: 30 },
      why: 'nothing saved',
    },
    {
      stored: { monthView: 'rolling', leaveAlert: true, leaveMinutes: 45 },
      reads: { monthView: 'rolling', leaveAlert: true, leaveMinutes: 45 },
      why: 'all of it',
    },
    { stored: { leaveMinutes: 5 }, reads: { leaveMinutes: 5 }, why: 'the least' },
    { stored: { leaveMinutes: 180 }, reads: { leaveMinutes: 180 }, why: 'the most' },
    { stored: { leaveMinutes: 4 }, reads: { leaveMinutes: 30 }, why: 'under the least' },
    { stored: { leaveMinutes: 181 }, reads: { leaveMinutes: 30 }, why: 'over the most' },
    { stored: { leaveMinutes: 20.5 }, reads: { leaveMinutes: 30 }, why: 'not whole' },
    { stored: { leaveMinutes: '45' }, reads: { leaveMinutes: 30 }, why: 'not a number' },
    { stored: { leaveAlert: 'yes' }, reads: { leaveAlert: false }, why: 'not a boolean' },
  ])('reads $why', ({ stored, reads }) => {
    expect(parseCalendarSettings(stored)).toMatchObject(reads);
  });
});
