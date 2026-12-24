import { readFileSync } from 'node:fs';
import { fireEvent, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WeekAgenda } from './WeekAgenda';

const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'].map((weekday, index) => ({
  date: `2026-12-${String(14 + index)}`,
  weekday,
  label: `Dec ${String(14 + index)}`,
  isToday: index === 0,
  lines: index === 1 ? [{ id: 'a', text: 'Appointment', colors: [], time: '10:00' }] : [],
}));

const month = {
  month: '2026-12-14',
  today: '2026-12-14',
  week: { from: '2026-12-14', to: '2026-12-20' },
  marked: [],
  onStep: () => undefined,
};

function week(dates: Parameters<typeof WeekAgenda>[0]['dates']) {
  renderUi(<WeekAgenda month={month} dates={dates} days={days} />);
}

describe('the opened week', () => {
  it('writes each day with its events whole', () => {
    week([]);
    expect(screen.getByText('Appointment')).toBeVisible();
    expect(screen.getByText('10:00')).toBeVisible();
    for (const { weekday } of days)
      expect(screen.getByRole('heading', { name: weekday })).toBeVisible();
  });

  it.each([
    { dates: [], says: 'Nothing this month' },
    {
      dates: [
        { id: 'd', text: 'Conference', colors: [], label: 'Thu, Dec 24', kind: 'allDay' as const },
      ],
      says: 'Conference',
    },
  ])('has its Dates panel say $says', ({ dates, says }) => {
    week(dates);
    expect(screen.getByText(says)).toBeVisible();
  });
});

describe('a week taller than the sheet', () => {
  it.each([
    { scrolled: 0, isMore: true },
    { scrolled: 500, isMore: false },
  ])('scrolled to $scrolled, the foot fades: $isMore', ({ scrolled, isMore }) => {
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(300);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(800);
    week([]);
    const box = screen.getByRole('heading', { name: 'Mon' }).closest<HTMLElement>('[data-more]');
    if (!box) throw new Error('no scroll box');
    box.scrollTop = scrolled;
    fireEvent.scroll(box);
    expect(box.dataset['more'] === 'true').toBe(isMore);
    vi.restoreAllMocks();
  });
});

// jsdom does no layout, so the wrapping is checked in the style sheet that carries it.
const css = readFileSync('src/shared/ds/calendar/WeekAgenda.module.css', 'utf8');
describe("the opened week's style", () => {
  it.each([
    { rule: 'days wrap into columns that hold a whole word', pattern: /auto-fill, minmax\(/ },
    { rule: 'the whole week is one row only when wide', pattern: /min-width: 90em[^}]*repeat\(7/s },
    { rule: 'words are never broken inside', pattern: /\.words \{[^}]*overflow-wrap: normal/ },
    { rule: 'the foot fades while there is more below', pattern: /\.scroll\[data-more\]/ },
  ])('has it: $rule', ({ pattern }) => {
    expect(css).toMatch(pattern);
  });
});
