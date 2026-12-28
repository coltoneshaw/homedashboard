import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MonthGrid } from './MonthGrid';
import type { MonthLine } from './MonthDays';

/*
jsdom has no layout. Every box is `box` tall and the nth child of a box is
40 tall, under the ones before it.
*/
const row = 40;

function layout(box: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    return { top: 0, bottom: place < 0 ? box : (place + 1) * row, height: row } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const line = (id: string, text: string, extra: Partial<MonthLine> = {}): MonthLine => ({
  id,
  text,
  on: '2026-12-22',
  colors: [],
  ...extra,
});

const four = [line('a', 'Soccer'), line('b', 'Piano'), line('c', 'Swim'), line('d', 'Book club')];

function ringed() {
  return screen
    .getAllByText(/^\d+$/)
    .filter((element) => element.getAttribute('aria-current') === 'date')
    .map((element) => element.textContent);
}

describe('MonthGrid', () => {
  it.each([
    { today: '2026-12-22', month: '2026-12-22', marked: ['22'] },
    { today: '2026-12-01', month: '2026-12-15', marked: ['1'] },
    { today: '2027-01-02', month: '2026-12-15', marked: ['2'] },
    { today: '2027-02-10', month: '2026-12-15', marked: [] },
  ])('rings $today as today in $month', ({ today, month, marked }) => {
    renderUi(<MonthGrid month={month} today={today} lines={[]} />);
    expect(ringed()).toEqual(marked);
  });

  it.each([
    { month: '2026-12-15', weeks: 5 },
    { month: '2027-02-10', weeks: 4 },
    { month: '2027-05-10', weeks: 6 },
  ])('draws $month in $weeks whole weeks', ({ month, weeks }) => {
    renderUi(<MonthGrid month={month} today="2026-12-22" lines={[]} />);
    expect(screen.getAllByText(/^\d+$/)).toHaveLength(weeks * 7);
  });

  it.each([
    { box: 0, shown: 4, more: null },
    { box: 400, shown: 4, more: null },
    { box: 100, shown: 2, more: '+2 more' },
    { box: 50, shown: 1, more: '+3 more' },
    { box: 20, shown: 0, more: '+4 more' },
  ])(
    'in a day $box tall shows $shown and says $more on the number line',
    ({ box, shown, more }) => {
      layout(box);
      renderUi(<MonthGrid month="2026-12-22" today="2026-12-22" lines={four} />);
      expect(screen.queryAllByText(/^(Soccer|Piano|Swim|Book club)$/)).toHaveLength(shown);
      if (more === null) expect(screen.queryByText(/more/)).toBeNull();
      else expect(screen.getByText(more)).toBeVisible();
    },
  );

  it.each([
    { what: 'a day with events', name: 'Dec 22: 4 on the calendar', day: '2026-12-22' },
    { what: 'an empty day', name: 'Dec 23: nothing on the calendar', day: '2026-12-23' },
    { what: "next month's day", name: 'Jan 1: nothing on the calendar', day: '2027-01-01' },
  ])('opens $what from anywhere on it', async ({ name, day }) => {
    layout(50);
    const onOpen = vi.fn();
    const onPick = vi.fn();
    renderUi(
      <MonthGrid
        month="2026-12-22"
        today="2026-12-22"
        lines={four}
        onOpen={onOpen}
        onPick={onPick}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name }));
    expect(onOpen).toHaveBeenCalledExactlyOnceWith(day);
    // Its lines are part of the day, not buttons of their own.
    expect(screen.queryByRole('button', { name: /Soccer/ })).toBeNull();
    expect(onPick).not.toHaveBeenCalled();
  });

  it.each([{ kind: 'special' as const }, { kind: 'travel' as const }, { kind: 'allDay' as const }])(
    'puts a date that matters ($kind) at the top of its day',
    ({ kind }) => {
      renderUi(
        <MonthGrid
          month="2026-12-22"
          today="2026-12-22"
          lines={[line('a', 'Swim'), line('b', 'Christmas', { kind })]}
        />,
      );
      expect(screen.getAllByText(/^(Swim|Christmas)$/).map((each) => each.textContent)).toEqual([
        'Christmas',
        'Swim',
      ]);
    },
  );

  it('presses a line by its id', async () => {
    const onPick = vi.fn();
    renderUi(
      <MonthGrid
        month="2026-12-22"
        today="2026-12-22"
        lines={[line('a', 'Swim')]}
        onPick={onPick}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Swim' }));
    expect(onPick).toHaveBeenCalledWith('a');
  });
});
