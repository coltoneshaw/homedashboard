import { readFileSync } from 'node:fs';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WeekAhead } from './WeekAhead';

/*
jsdom has no layout, so this draws one, the way FitList is laid out: every
list is `room` tall, its rows box takes all of it less the "+N more" line
(24) and a gap (8) when the line is drawn after it, and a row is 40 tall. The
week's box is `width` wide (0 is unmeasured, drawn as seven columns).
*/
const row = 40;
const line = 24;
const gap = 8;

function isRows(element: Element) {
  return element.getAttribute('role') === 'list';
}

function layout(room: number, width = 0) {
  const rowsRoom = (rows: Element) =>
    Math.max(
      0,
      room - (rows.nextElementSibling?.hasAttribute('data-more') === true ? line + gap : 0),
    );
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(width);
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return isRows(this) ? rowsRoom(this) : room;
  });
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const parent = this.parentElement;
    if (parent && this.dataset['more'] !== undefined) {
      const rows = this.previousElementSibling;
      const top = rows ? rowsRoom(rows) + gap : 0;
      return { top, bottom: top + line, height: line } as DOMRect;
    }
    if (parent && this.getAttribute('role') === 'listitem') {
      const place = [...parent.children].indexOf(this);
      return { top: place * row, bottom: (place + 1) * row, height: row } as DOMRect;
    }
    const box = isRows(this) ? rowsRoom(this) : room;
    return { top: 0, bottom: box, height: box } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const names = ['Soccer', 'Piano', 'Swim', 'Book club'];
const days = [
  {
    date: '2026-12-14',
    weekday: 'Mon',
    day: 14,
    lines: names.map((name) => ({ id: name, text: name, colors: ['blue'] })),
  },
  {
    date: '2026-12-15',
    weekday: 'Tue',
    day: 15,
    lines: [{ id: 'dentist', text: 'Dentist', colors: ['pink'] }],
  },
];
const all = [...names, 'Dentist'];

function expectShown(shown: readonly string[], more: string | null) {
  for (const name of all) {
    if (shown.includes(name)) expect(screen.getByText(name)).toBeVisible();
    else expect(screen.queryByText(name)).toBeNull();
  }
  if (more) expect(screen.getByText(more)).toBeVisible();
  else expect(screen.queryByText(/more$|events( on .*)?$/)).toBeNull();
}

describe('the week on a tile that cannot grow', () => {
  // Wide (seven columns) each day is its own list and its heading says what did
  // not fit, so the lines keep the room; narrow the week is one list.
  it.each([
    { width: 0, room: 400, shown: all, more: null },
    { width: 0, room: 112, shown: ['Soccer', 'Piano', 'Dentist'], more: '+2' },
    { width: 0, room: 72, shown: ['Soccer', 'Dentist'], more: '+3' },
    { width: 0, room: 48, shown: ['Soccer', 'Dentist'], more: '+3' },
    { width: 390, room: 400, shown: all, more: null },
    { width: 390, room: 112, shown: ['Soccer', 'Piano'], more: '+3 more' },
    { width: 390, room: 0, shown: [], more: '5 entries this week' },
  ])(
    '$width wide with $room for each list shows $shown and $more',
    ({ width, room, shown, more }) => {
      layout(room, width);
      renderUi(<WeekAhead days={days} onOpen={vi.fn()} />);
      expectShown(shown, more);
    },
  );

  it.each([
    { width: 0, name: '3 more on Mon 14' },
    { width: 390, name: 'Show all 5 entries this week' },
  ])('$width wide, "$name" opens the calendar', async ({ width, name }) => {
    layout(72, width);
    const onOpen = vi.fn();
    renderUi(<WeekAhead days={days} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole('button', { name }));
    expect(onOpen).toHaveBeenCalled();
  });

  it('names each day on its first row when narrow', () => {
    layout(400, 390);
    renderUi(<WeekAhead days={days} onOpen={vi.fn()} />);
    const list = screen.getByRole('list', { name: 'This week' });
    expect(within(list).getAllByText('Mon')).toHaveLength(1);
    expect(within(list).getByText('Tue')).toBeVisible();
  });

  it.each([
    {
      from: '2026-12-15',
      to: '2026-12-16',
      order: ['Soccer', 'Piano', 'Swim', 'Book club', 'Away', 'Dentist'],
    },
    {
      from: '2026-12-10',
      to: '2026-12-14',
      order: ['Away', 'Soccer', 'Piano', 'Swim', 'Book club', 'Dentist'],
    },
  ])(
    'narrow, a span from $from to $to sits at the top of each day it covers',
    ({ from, to, order }) => {
      layout(400, 390);
      renderUi(
        <WeekAhead
          days={days}
          spans={[{ id: 'away', title: 'Away', color: 'blue', from, to }]}
          onOpen={vi.fn()}
        />,
      );
      const list = screen.getByRole('list', { name: 'This week' });
      expect(
        within(list)
          .getAllByText(/^(Soccer|Piano|Swim|Book club|Away|Dentist)$/)
          .map((each) => each.textContent),
      ).toEqual(order);
    },
  );

  it("names each day's list and its line by the day when wide", () => {
    layout(48);
    renderUi(<WeekAhead days={days} onOpen={vi.fn()} />);
    expect(screen.getByRole('list', { name: 'Events on Mon 14' })).toBeVisible();
    expect(screen.getByRole('list', { name: 'Events on Tue 15' })).toBeVisible();
    expect(screen.getByRole('button', { name: '3 more on Mon 14' })).toBeVisible();
    expect(screen.queryByRole('button', { name: /more on Tue 15/ })).toBeNull();
  });

  it('shows a day with nothing on when narrow', () => {
    layout(400, 390);
    renderUi(
      <WeekAhead
        days={[...days, { date: '2026-12-16', weekday: 'Wed', day: 16, lines: [] }]}
        onOpen={vi.fn()}
      />,
    );
    const list = screen.getByRole('list', { name: 'This week' });
    expect(within(list).getByText('Wed')).toBeVisible();
    expect(within(list).getByText('Nothing on')).toBeVisible();
  });

  it('puts back and next under the label when narrow, beside it when wide', () => {
    layout(400, 390);
    renderUi(
      <WeekAhead days={days} onOpen={vi.fn()} nav={<button type="button">Next week</button>} />,
    );
    expect(screen.getByRole('button', { name: 'Next week' })).toBeVisible();
  });
});

describe('a tile too short for the week', () => {
  // The week's box holds more than it is given by `over`; 0 is a week that fits.
  it.each([
    { over: 0, list: 'Events on Mon 14', gone: 'This week' },
    { over: 50, list: 'This week', gone: 'Events on Mon 14' },
  ])('with $over too much draws the list "$list" and not "$gone"', ({ over, list, gone }) => {
    layout(100);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return this.dataset['fits'] === undefined ? 0 : 100 + over;
    });
    renderUi(<WeekAhead days={days} onOpen={vi.fn()} />);
    expect(screen.getByRole('list', { name: list })).toBeInTheDocument();
    expect(screen.queryByRole('list', { name: gone })).toBeNull();
  });
});

describe("a day's heading in seven columns", () => {
  // jsdom has no layout, so this holds what the heading is told: it may wrap, with a real gap
  // between the name and the number, and its side padding narrows only in a narrow column.
  it('lets the name and the number wrap, with a gap that is valid CSS', () => {
    layout(400);
    renderUi(<WeekAhead days={days} />);
    const group = screen.getAllByText('Mon')[0]?.parentElement;
    expect(group?.style.getPropertyValue('--group-wrap')).toBe('wrap');
    const gap = group?.style.getPropertyValue('--group-gap') ?? '';
    expect(gap).toMatch(/var\(--mantine-spacing-xs\)/);
    expect(gap).not.toMatch(/(^|\s)(xs|sm|md|lg|xl)(\s|$)/);
  });

  it('narrows its side padding by the column, not by the page', () => {
    const css = readFileSync(`${import.meta.dirname}/WeekAhead.module.css`, 'utf8');
    expect(css).toMatch(/\.dayCell \{\s*display: flex;/);
    expect(css).toMatch(
      /\.dayCell \.dayHead \{[^}]*flex: 1 1 auto;[^}]*padding-inline: var\(--mantine-spacing-sm\)/,
    );
    expect(css).toMatch(
      /@container \(max-width: 6em\) \{\s*\.dayCell \.dayHead \{\s*padding-inline: calc/,
    );
  });
});

describe('the week on a tile that grows', () => {
  it.each([{ width: 0 }, { width: 390 }])('$width wide shows every line', ({ width }) => {
    layout(40, width);
    renderUi(<WeekAhead days={days} />);
    expectShown(all, null);
  });

  it('counts the lines past the most a day gets', () => {
    layout(400);
    renderUi(<WeekAhead days={days} maxLines={3} />);
    expect(screen.queryByText('Book club')).toBeNull();
    expect(screen.getByText('+1 more')).toBeVisible();
  });
});

describe('a date that matters in the week', () => {
  it.each([{ kind: 'special' as const }, { kind: 'travel' as const }, { kind: 'allDay' as const }])(
    'sits at the top of its day: $kind',
    ({ kind }) => {
      renderUi(
        <WeekAhead
          days={[
            {
              date: '2026-12-24',
              weekday: 'Thu',
              day: 24,
              lines: [
                { id: 'a', text: 'Dinner at 5:00', colors: [] },
                { id: 'b', text: 'Christmas Eve', colors: [], kind },
              ],
            },
          ]}
        />,
      );
      expect(
        screen.getAllByText(/^(Dinner at 5:00|Christmas Eve)$/).map((each) => each.textContent),
      ).toEqual(['Christmas Eve', 'Dinner at 5:00']);
    },
  );
});
