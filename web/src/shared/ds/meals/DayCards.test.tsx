import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  fitLayout as layout,
  fitRow as row,
  fitLine as line,
  fitGap as gap,
} from '@/test/fitLayout';
import { renderUi } from '@/test/renderUi';
import { stubResizeObservers } from '@/test/resizeObservers';
import { DayCards } from './DayCards';
import { MealCard } from './MealCard';

afterEach(() => {
  vi.restoreAllMocks();
});

const week = ['Mon 21', 'Tue 22', 'Wed 23', 'Thu 24', 'Fri 25', 'Sat 26', 'Sun 27'];

function drawn() {
  const list = screen.getByRole('list', { name: "The week's dinners" });
  return within(list)
    .getAllByRole('listitem')
    .map((item) => within(item).getByText(/^\w{3} \d\d/).textContent);
}

function Week({ keep, onMore }: { keep: number; onMore: () => void }) {
  return (
    <DayCards label="The week's dinners" keep={keep} onMore={onMore}>
      {week.map((day) => (
        <MealCard key={day} day={day} />
      ))}
    </DayCards>
  );
}

const tall = new Set(['Fri 25', 'Sat 26', 'Sun 27']);

/**
The day a card is for, by its words.
*/
function dayOf(element: Element) {
  return /^\w{3} \d\d/.exec(element.textContent)?.[0] ?? '';
}

/*
jsdom has no layout: cards one under another, each `heightOf` its day, in a
list `room` tall less the line and a gap when the line is drawn after it.
*/
function unevenLayout(room: number, heightOf: (day: string) => number) {
  const rowsRoom = (rows: Element) =>
    room - (rows.nextElementSibling?.hasAttribute('data-more') === true ? line + gap : 0);
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return this.getAttribute('role') === 'list' ? rowsRoom(this) : room;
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
      const before = [...parent.children].slice(0, [...parent.children].indexOf(this));
      const top = before.reduce((sum, card) => sum + heightOf(dayOf(card)), 0);
      const height = heightOf(dayOf(this));
      return { top, bottom: top + height, height } as DOMRect;
    }
    if (this.style.height === 'var(--wall-touch)') {
      return { top: 0, bottom: line, height: line } as DOMRect;
    }
    const height = this.getAttribute('role') === 'list' ? rowsRoom(this) : room;
    return { top: 0, bottom: height, height } as DOMRect;
  });
}

// Cards two across, 40 tall a row in the layout jsdom is given.
const rows = (count: number) => count * row + gap + line;

const isLean = () =>
  screen.getByRole('list', { name: "The week's dinners" }).parentElement?.hasAttribute('data-lean');

describe('the week in a tile of fixed height', () => {
  it.each([
    { name: 'today early in the week', keep: 0, room: rows(1), shown: ['Mon 21', 'Tue 22'] },
    { name: 'today mid-week', keep: 2, room: rows(1), shown: ['Wed 23', 'Thu 24'] },
    {
      name: 'today mid-week, two rows',
      keep: 2,
      room: rows(2),
      shown: ['Wed 23', 'Thu 24', 'Fri 25', 'Sat 26'],
    },
    // The week ends first: the cards start earlier, so today is still drawn.
    { name: 'today the last day', keep: 6, room: rows(1), shown: ['Sat 26', 'Sun 27'] },
    // A week that does not hold today (findIndex gives -1): from its first day.
    { name: 'a week without today', keep: -1, room: rows(1), shown: ['Mon 21', 'Tue 22'] },
  ])('draws whole cards and never leaves out today: $name', ({ keep, room, shown }) => {
    layout(room, { across: 2 });
    renderUi(<Week keep={keep} onMore={() => undefined} />);
    expect(drawn()).toEqual(shown);
    expect(screen.getByText(`+${String(week.length - shown.length)} more`)).toBeVisible();
    // Cards left out: the box asks for no more room than the cards drawn.
    expect(screen.getByRole('list', { name: "The week's dinners" })).toHaveAttribute('data-short');
  });

  // Cards one under another, each as tall as its own content: early days
  // short (not planned), the last three tall (a picture). The fit is measured
  // from today, so today's tall card is never measured short and left out.
  it.each([
    { name: 'today the first tall day', keep: 4, shown: ['Fri 25'], floor: 90 },
    {
      name: 'today a short day before the tall ones',
      keep: 2,
      shown: ['Wed 23', 'Thu 24'],
      floor: 40,
    },
  ])('measures from today when the cards are uneven: $name', ({ keep, shown, floor }) => {
    unevenLayout(130, (day) => (tall.has(day) ? 90 : 40));
    renderUi(<Week keep={keep} onMore={() => undefined} />);
    expect(drawn()).toEqual(shown);
    // What the tile is asked for is today's row, not Monday's.
    expect(screen.getByRole('list', { name: "The week's dinners" }).style.minHeight).toBe(
      `${String(floor)}px`,
    );
  });

  // No card fits with its picture: the cards leave the picture out (data-lean)
  // and the week is measured again. A room for one card is not leaned.
  const onBoard = (
    <div data-board>
      <div data-tile>
        <Week keep={0} onMore={() => undefined} />
      </div>
    </div>
  );

  it.each([
    { name: 'no room for one card', room: row / 2, expected: true },
    { name: 'room for one card', room: rows(1), expected: false },
  ])('leaves the picture out only when no card fits: $name', ({ room, expected }) => {
    layout(room, { across: 2 });
    renderUi(onBoard);
    expect(isLean()).toBe(expected);
  });

  // The way back is the page's room: more room for the board and the cards
  // draw their picture again. The floor the lean cards keep can grow the tile,
  // which is not more room: the week stays lean and does not turn back and forth.
  it.each([
    { name: 'the page has more room', canGrow: false, room: rows(1), expected: false },
    { name: 'the lean floor grows the tile', canGrow: true, room: row / 2, expected: true },
  ])('goes back to the picture when $name', ({ canGrow, room, expected }) => {
    const observers = stubResizeObservers();
    layout(row / 2, { across: 2, canGrow });
    renderUi(onBoard);
    expect(isLean()).toBe(true);
    layout(room, { across: 2, canGrow });
    act(() => {
      observers.sized(
        (target) => target instanceof HTMLElement && target.dataset['board'] !== undefined,
      );
    });
    expect(isLean()).toBe(expected);
    vi.unstubAllGlobals();
  });

  it('draws every card when they all fit, with no line', () => {
    layout(400, { across: 2 });
    renderUi(<Week keep={2} onMore={() => undefined} />);
    expect(drawn()).toEqual(week);
    expect(screen.queryByText(/more$/)).toBeNull();
    expect(screen.getByRole('list', { name: "The week's dinners" })).not.toHaveAttribute(
      'data-short',
    );
  });

  // jsdom cannot grow the tile: the floor the cards ask it for is what shows
  // they are all drawn where it grows (seven cards two across, four rows).
  it('asks a tile that grows for every card', () => {
    layout(rows(4), { across: 2, canGrow: true });
    renderUi(<Week keep={2} onMore={() => undefined} />);
    const list = screen.getByRole('list', { name: "The week's dinners" });
    expect(list.style.minHeight).toBe(`${String(4 * row)}px`);
    // Measured at their own height; only then may the cards stretch to the rows.
    expect(list).toHaveAttribute('data-fill');
  });

  it('"+N more" is a button that opens the whole week', async () => {
    layout(rows(1), { across: 2 });
    const onMore = vi.fn();
    renderUi(<Week keep={2} onMore={onMore} />);
    await userEvent.click(screen.getByRole('button', { name: 'Show all 7 dinners' }));
    expect(onMore).toHaveBeenCalledOnce();
  });

  it.each([
    { name: 'a step still to do', isDone: false, mark: 'Start by 9:00 AM' },
    { name: 'a step done', isDone: true, mark: 'Start by 9:00 AM' },
  ])('a drawn day keeps its prep mark: $name', ({ isDone, mark }) => {
    layout(rows(1), { across: 2 });
    renderUi(
      <DayCards label="The week's dinners" keep={0} onMore={() => undefined}>
        {week.map((day) => (
          <MealCard
            key={day}
            day={day}
            meal={{ title: 'Pasta bake', prep: [{ note: 'Start', atTime: '09:00', isDone }] }}
            onPrepToggle={() => undefined}
          />
        ))}
      </DayCards>,
    );
    const first = within(screen.getByRole('list', { name: "The week's dinners" })).getAllByRole(
      'listitem',
    )[0];
    expect(first && within(first).getByText(mark)).toBeVisible();
  });
});
