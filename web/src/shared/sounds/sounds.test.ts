import { beforeEach, describe, expect, it } from 'vitest';
import { calendarEvent, calendarEventSource, sounds } from '@/test/wireFixtures';
import { dueChimes, canSound } from './chimes';
import { clockOf, isRinging, leftOn, parseTimers, resetTimers, timerActions } from './timers';

function storedTimers() {
  const raw: unknown = JSON.parse(localStorage.getItem('home.timers') ?? '[]');
  return parseTimers(raw);
}

const at = (iso: string) => Date.parse(iso);

describe('dueChimes', () => {
  const event = calendarEvent({ start: '2026-12-14T23:00:00Z' });
  it('chimes inside the lead time of a calendar that chimes, and not before or after', () => {
    expect(dueChimes([event], sounds(), at('2026-12-14T22:49:00Z'))).toEqual([]);
    expect(dueChimes([event], sounds(), at('2026-12-14T22:50:00Z'))).toHaveLength(1);
    expect(dueChimes([event], sounds(), at('2026-12-14T23:00:00Z'))).toEqual([]);
  });
  it('is quiet for a calendar that is off, and reads the feed from the event sources', () => {
    const jos = calendarEvent({ sources: [calendarEventSource({ feedId: 2, feedName: 'Jo' })] });
    expect(dueChimes([jos], sounds(), at('2026-12-14T22:57:00Z'))).toEqual([]);
    const both = calendarEvent({
      sources: [
        calendarEventSource({ feedId: 2, feedName: 'Jo' }),
        calendarEventSource({ feedId: 1, feedName: 'Family' }),
      ],
    });
    expect(dueChimes([both], sounds(), at('2026-12-14T22:57:00Z'))).toHaveLength(1);
  });
  it('skips all-day events', () => {
    expect(
      dueChimes([calendarEvent({ isAllDay: true })], sounds(), at('2026-12-14T22:57:00Z')),
    ).toEqual([]);
  });
});

describe('canSound', () => {
  it('needs a touch, no mute and no quiet hours', () => {
    expect(canSound(sounds(), true)).toBe(true);
    expect(canSound(sounds(), false)).toBe(false);
    expect(canSound(sounds({ muted: true }), true)).toBe(false);
    expect(canSound(sounds({ quietNow: true }), true)).toBe(false);
    expect(canSound(undefined, true)).toBe(false);
  });
});

describe('timers', () => {
  beforeEach(() => {
    localStorage.clear();
  });
  it('runs, pauses, adds a minute and rings', () => {
    timerActions.start('Pasta', 5, 1000);
    const stored = storedTimers();
    expect(stored).toHaveLength(1);
    const [timer] = stored;
    if (!timer) throw new Error('no timer');
    expect(leftOn(timer, 1000 + 60_000)).toBe(240_000);
    expect(isRinging(timer, 1000 + 300_000)).toBe(true);
    timerActions.pause(timer.id, 61_000);
    const paused = storedTimers()[0];
    expect(paused?.pausedLeft).toBe(240_000);
    timerActions.addMinute(timer.id, 70_000);
    expect(storedTimers()[0]?.pausedLeft).toBe(300_000);
    timerActions.remove(timer.id);
    expect(localStorage.getItem('home.timers')).toBe('[]');
  });
  it('survives a reload and drops what is stored wrong', () => {
    localStorage.setItem(
      'home.timers',
      JSON.stringify([{ id: 'a', name: 'Eggs', totalMs: 600_000, endsAt: 5 }, { id: 3 }, 'x']),
    );
    resetTimers();
    expect(storedTimers()).toHaveLength(1);
    expect(parseTimers('nonsense')).toEqual([]);
  });
  it('writes the clock', () => {
    expect(clockOf(462_000)).toBe('7:42');
    expect(clockOf(0)).toBe('0:00');
    expect(clockOf(3_725_000)).toBe('1:02:05');
  });
});

describe('dueChimes leave time', () => {
  it('says when to leave from a travel block that ends as the event starts', () => {
    const events = [
      calendarEvent({
        id: 'e1',
        title: 'Dentist',
        start: '2026-12-14T23:00:00Z',
        timeLabel: '3:30',
        startLabel: '3:30',
      }),
      calendarEvent({
        id: 't1',
        kind: 'travel',
        start: '2026-12-14T22:50:00Z',
        end: '2026-12-14T23:00:00Z',
        timeLabel: '3:20 to 3:30',
        startLabel: '3:20',
      }),
    ];
    const due = dueChimes(events, sounds(), at('2026-12-14T22:55:00Z'));
    expect(due.find((chime) => chime.title === 'Dentist')?.leaveLabel).toBe('3:20');
  });
});
