import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WeekAhead } from './WeekAhead';

/*
jsdom has no layout. Every box is `box` tall, the nth child of a box is 40
tall and sits under the ones before it, and the "+N more" line is 24 tall.
*/
const row = 40;
const line = 24;

function layout(box: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    const height = this.dataset['more'] === undefined ? row : line;
    return { top: 0, bottom: place < 0 ? box : place * row + height, height } as DOMRect;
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
];

describe('a day of the week in a box that cannot grow', () => {
  it.each([
    { box: 0, shown: names, more: null },
    { box: 400, shown: names, more: null },
    { box: 160, shown: names, more: null },
    { box: 144, shown: names.slice(0, 3), more: '+1 more' },
    { box: 130, shown: names.slice(0, 2), more: '+2 more' },
    { box: 40, shown: names.slice(0, 1), more: '+3 more' },
  ])('in $box shows $shown and $more', ({ box, shown, more }) => {
    layout(box);
    renderUi(<WeekAhead days={days} onOpen={vi.fn()} />);
    for (const name of names) {
      if (shown.includes(name)) expect(screen.getByText(name)).toBeVisible();
      else expect(screen.queryByText(name)).toBeNull();
    }
    if (more) expect(screen.getByRole('button', { name: more })).toBeVisible();
    else expect(screen.queryByText(/more$/)).toBeNull();
  });

  it('adds the lines past the most a day gets to the count', () => {
    layout(400);
    renderUi(<WeekAhead days={days} maxLines={3} onOpen={vi.fn()} />);
    expect(screen.queryByText('Book club')).toBeNull();
    expect(screen.getByText('+1 more')).toBeVisible();
  });

  it('leads to the calendar from the line', async () => {
    layout(130);
    const onOpen = vi.fn();
    renderUi(<WeekAhead days={days} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole('button', { name: '+2 more' }));
    expect(onOpen).toHaveBeenCalled();
  });

  it('shows every line where there is no calendar to open', () => {
    layout(40);
    renderUi(<WeekAhead days={days} />);
    for (const name of names) expect(screen.getByText(name)).toBeVisible();
    expect(screen.queryByText(/more$/)).toBeNull();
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
