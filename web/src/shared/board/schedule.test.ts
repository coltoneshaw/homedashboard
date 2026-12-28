import { describe, expect, it } from 'vitest';
import { outputAsk, showWhen, shownState } from '@/test/wireFixtures';
import type { Schedule, ShowWhen, ShownState } from '@/lib/wire';
import { hiddenNow, hoursOn, isOn, scheduleWords, shownAt, shownWords } from './schedule';
import type { Placement } from './widget';

/*
A mask with hours from..to-1 on.
*/
function span(from: number, to: number) {
  return ((1 << (to - from)) - 1) << from;
}

/*
Seven masks, Monday first; days not given have no hours.
*/
function week(...masks: number[]) {
  return Array.from({ length: 7 }, (_, day) => masks[day] ?? 0);
}

function every(mask: number) {
  return Array.from({ length: 7 }, () => mask);
}

function at(hour: number, minute = 0) {
  return hour * 60 + minute;
}

function plain(id: string, schedule?: Schedule): Placement {
  return { id, widget: id, size: '1x1', ...(schedule && { schedule }) };
}

function shownIds(items: readonly Placement[], day: string, minutes: number) {
  return shownAt(items, { today: day, minutes }).map((placement) => placement.id);
}

function words(...masks: number[]) {
  return scheduleWords({ hours: week(...masks) });
}

// 2026-12-14 is a Monday, 2026-12-20 a Sunday.
const MONDAY = '2026-12-14';
const TUESDAY = '2026-12-15';
const SUNDAY = '2026-12-20';

const SIX_TO_NINE = span(6, 9);
const LATE = span(23, 24);
const SEVEN_TO_EIGHT = span(7, 8);
const NEARLY_ALL = every(span(0, 23));
const EVENINGS = every(span(19, 22));
const ALL_DAY = every(span(0, 24));
const SIX_TO_NINE_EVERY_DAY = every(SIX_TO_NINE);
const RUNS = every(span(6, 9) | span(15, 17));
const TO_MIDNIGHT = every(span(22, 24));
const WHOLE_MONDAY = week(span(0, 24));
const SUNDAY_FIRST_HOUR = week(0, 0, 0, 0, 0, 0, span(0, 1));
const EARLY_TUESDAY = week(0, SEVEN_TO_EIGHT);
const LATE_MONDAY = week(LATE);
const WORKDAYS = week(SIX_TO_NINE, SIX_TO_NINE, SIX_TO_NINE, SIX_TO_NINE, SIX_TO_NINE);

describe('isOn', () => {
  it('is always on with no schedule', () => {
    expect(isOn(undefined, MONDAY, at(3))).toBe(true);
  });

  it('is on from the first minute of an hour to the last, and off at the end', () => {
    const schedule: Schedule = { hours: SIX_TO_NINE_EVERY_DAY };
    expect(isOn(schedule, MONDAY, at(5, 59))).toBe(false);
    expect(isOn(schedule, MONDAY, at(6))).toBe(true);
    expect(isOn(schedule, MONDAY, at(8, 59))).toBe(true);
    expect(isOn(schedule, MONDAY, at(9))).toBe(false);
  });

  it('holds 23:00 to 24:00 and does not carry into the next day', () => {
    const schedule: Schedule = { hours: LATE_MONDAY };
    expect(isOn(schedule, MONDAY, at(23, 59))).toBe(true);
    expect(isOn(schedule, TUESDAY, at(0))).toBe(false);
  });

  it('reads Monday as the first mask and Sunday as the last', () => {
    const monday: Schedule = { hours: WHOLE_MONDAY };
    expect(isOn(monday, MONDAY, at(12))).toBe(true);
    expect(isOn(monday, SUNDAY, at(12))).toBe(false);
    const sunday: Schedule = { hours: SUNDAY_FIRST_HOUR };
    expect(isOn(sunday, SUNDAY, at(0, 30))).toBe(true);
    expect(isOn(sunday, MONDAY, at(0, 30))).toBe(false);
  });
});

describe('hoursOn and scheduleWords', () => {
  it('lists the runs of today', () => {
    const schedule: Schedule = { hours: RUNS };
    expect(hoursOn(schedule, MONDAY)).toEqual([
      [6, 9],
      [15, 17],
    ]);
    expect(hoursOn({ hours: EARLY_TUESDAY }, MONDAY)).toEqual([]);
  });

  it('runs to midnight', () => {
    expect(hoursOn({ hours: TO_MIDNIGHT }, MONDAY)).toEqual([[22, 24]]);
  });

  it('writes days and hours', () => {
    expect(scheduleWords({ hours: WORKDAYS })).toBe('Mon to Fri, 6 AM to 9 AM');
    expect(scheduleWords({ hours: EVENINGS })).toBe('Every day, 7 PM to 10 PM');
    expect(words(SIX_TO_NINE, 0, SIX_TO_NINE)).toBe('Mon, Wed, 6 AM to 9 AM');
    expect(scheduleWords({ hours: ALL_DAY })).toBe('Every day, all day');
    expect(words(SIX_TO_NINE, SEVEN_TO_EIGHT)).toBe('Different hours each day');
  });
});

describe('shownAt', () => {
  const leave: Schedule = { hours: WORKDAYS, whileOff: 'replace', replaceWith: 'plan' };
  const evening: Schedule = { hours: EVENINGS, whileOff: 'closeUp' };
  const items = [plain('day'), plain('leave', leave), plain('plan', evening), plain('weather')];

  it('shows the tile in the morning and the others close up around it', () => {
    expect(shownIds(items, MONDAY, at(7, 30))).toEqual(['day', 'leave', 'weather']);
  });

  it('puts the stand-in in its place in the evening', () => {
    expect(shownIds(items, MONDAY, at(19, 30))).toEqual(['day', 'plan', 'weather']);
  });

  it('closes up when the stand-in is off too', () => {
    expect(shownIds(items, MONDAY, at(12))).toEqual(['day', 'weather']);
  });

  it('never shows the tile at the weekend, only the stand-in in its hours', () => {
    expect(shownIds(items, SUNDAY, at(7, 30))).toEqual(['day', 'weather']);
    expect(shownIds(items, SUNDAY, at(20))).toEqual(['day', 'plan', 'weather']);
  });

  it('swaps at the turn of the day', () => {
    const late: Schedule = { hours: NEARLY_ALL, whileOff: 'replace', replaceWith: 'b' };
    const board = [plain('a', late), plain('b')];
    expect(shownIds(board, MONDAY, at(23, 59))).toEqual(['b']);
    expect(shownIds(board, TUESDAY, at(0))).toEqual(['a']);
  });

  it('keeps every tile while arranging', () => {
    expect(shownAt(items, { today: MONDAY, minutes: at(12) }, true)).toBe(items);
  });
});

describe("shownAt with the server's answer", () => {
  const ask: ShowWhen = showWhen({
    ask: outputAsk({ key: 'fitness.workouts' }),
    test: 'any',
    whileOff: 'closeUp',
  });
  function when(id: string, state: ShownState['state'], schedule?: Schedule): Placement {
    return { ...plain(id, schedule), showWhen: ask, shown: shownState({ state }) };
  }
  const swap: Schedule = { hours: ALL_DAY, whileOff: 'replace', replaceWith: 'b' };

  it.each([
    { name: 'a clear no closes up', board: [when('a', 'hidden'), plain('c')], ids: ['c'] },
    { name: 'a yes shows', board: [when('a', 'shown'), plain('c')], ids: ['a', 'c'] },
    { name: 'unknown keeps the tile', board: [when('a', 'unknown'), plain('c')], ids: ['a', 'c'] },
    { name: 'no answer yet keeps the tile', board: [{ ...plain('a'), showWhen: ask }], ids: ['a'] },
    {
      name: 'a clear no swaps in the stand-in',
      board: [when('a', 'hidden', swap), plain('b')],
      ids: ['b'],
    },
    {
      name: 'a stand-in the server hides does not stand in',
      board: [when('a', 'hidden', swap), when('b', 'hidden')],
      ids: [],
    },
  ])('$name', ({ board, ids }) => {
    const hidden = new Set(hiddenNow(board));
    const shown = shownAt(board, { today: MONDAY, minutes: at(12), hidden });
    expect(shown.map((placement) => placement.id)).toEqual(ids);
  });

  it('keeps a hidden tile while arranging', () => {
    const board = [when('a', 'hidden')];
    expect(shownAt(board, { today: MONDAY, minutes: at(12), hidden: new Set(['a']) }, true)).toBe(
      board,
    );
  });
});

describe('shownWords', () => {
  it.each([
    { shown: undefined, want: undefined },
    { shown: { state: 'shown' }, want: undefined },
    { shown: { state: 'hidden' }, want: 'Hidden now' },
    { shown: { state: 'unknown' }, want: 'No answer' },
    { shown: { state: 'unknown', reason: 'off' }, want: 'Module is off' },
    { shown: { state: 'unknown', reason: 'gone' }, want: 'Number is gone' },
    { shown: { state: 'unknown', reason: 'slow' }, want: 'No answer' },
    { shown: { state: 'unknown', reason: 'failed' }, want: 'Number failed' },
  ] as const)('$shown says $want', ({ shown, want }) => {
    expect(shownWords(shown)).toBe(want);
  });
});
