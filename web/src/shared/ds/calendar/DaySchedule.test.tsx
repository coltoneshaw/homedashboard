import { fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DaySchedule } from './DaySchedule';

const event = (id: string, title: string, start: number, end: number) => ({
  id,
  title,
  start,
  end,
});

const standup = event('a', 'Team stand-up', 9 * 60, 10 * 60);
const dentist = event('b', 'Dentist', 9 * 60 + 30, 10 * 60 + 30);
const lunch = event('c', 'Lunch', 12 * 60, 13 * 60);

function day(alexEvents: ReturnType<typeof event>[]) {
  renderUi(
    <DaySchedule
      date="2026-12-14"
      fromHour={7}
      toHour={21}
      people={[
        { id: 1, name: 'Alex', color: 'blue', events: alexEvents },
        { id: 2, name: 'Jo', color: 'pink', events: [] },
      ]}
    />,
  );
}

describe("an overlap in someone's day", () => {
  it.each([
    { events: [standup], more: null },
    { events: [standup, lunch], more: null },
    { events: [standup, dentist], more: '1 more for Alex' },
    {
      events: [standup, dentist, event('d', 'Call', 9 * 60 + 45, 10 * 60 + 15)],
      more: '2 more for Alex',
    },
    { events: [standup, dentist, lunch], more: '1 more for Alex' },
  ])('with $events.length events says $more and keeps the first', ({ events, more }) => {
    day(events);
    expect(screen.getByText(/Team stand-up/)).toBeVisible();
    if (more) expect(screen.getByRole('button', { name: more })).toBeVisible();
    else expect(screen.queryByRole('button', { name: /more for/ })).toBeNull();
    if (more) {
      const count = more.slice(0, more.indexOf(' '));
      expect(screen.getByText(`+${count}`)).toBeVisible();
    }
    if (more && events.length > 1) expect(screen.queryByText(/Dentist/)).toBeNull();
  });

  it.each([
    { events: [standup, dentist], hidden: ['Dentist'] },
    {
      events: [standup, dentist, event('d', 'Call', 9 * 60 + 45, 10 * 60 + 15)],
      hidden: ['Dentist', 'Call'],
    },
  ])('lists what it left out, whole with its times: $hidden', async ({ events, hidden }) => {
    day(events);
    await userEvent.click(
      screen.getByRole('button', { name: `${String(hidden.length)} more for Alex` }),
    );
    const dialog = await screen.findByRole('dialog', { name: "Alex's day" });
    for (const title of hidden) expect(within(dialog).getByText(title)).toBeVisible();
    expect(within(dialog).getByText('9:30 AM to 10:30 AM')).toBeVisible();
  });

  it('opens an event left out from its list', async () => {
    const onPick = vi.fn();
    renderUi(
      <DaySchedule
        date="2026-12-14"
        fromHour={7}
        toHour={21}
        onPick={onPick}
        people={[{ id: 1, name: 'Alex', color: 'blue', events: [standup, dentist] }]}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: '1 more for Alex' }));
    await userEvent.click(await screen.findByText('Dentist'));
    expect(onPick).toHaveBeenCalledWith('b');
  });

  it.each([
    { width: 90, shown: ['Team stand-up'], more: '1 more for Alex' },
    { width: 200, shown: ['Team stand-up', 'Dentist'], more: null },
    { width: 400, shown: ['Team stand-up', 'Dentist'], more: null },
  ])('in a column $width wide keeps $shown side by side', ({ width, shown, more }) => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(width);
    day([standup, dentist]);
    for (const title of shown) expect(screen.getByText(new RegExp(title))).toBeVisible();
    if (more) expect(screen.getByRole('button', { name: more })).toBeVisible();
    else expect(screen.queryByRole('button', { name: /more for/ })).toBeNull();
    vi.restoreAllMocks();
  });
});

describe('three events at one hour', () => {
  const call = event('d', 'Call', 9 * 60, 10 * 60);
  const lesson = event('e', 'Piano lesson', 9 * 60, 10 * 60);
  it.each([
    { size: 'phone', width: 60, shown: ['Team stand-up'], hidden: ['Call', 'Piano lesson'] },
    { size: 'laptop', width: 200, shown: ['Team stand-up', 'Call'], hidden: ['Piano lesson'] },
    { size: 'wall', width: 400, shown: ['Call', 'Piano lesson', 'Team stand-up'], hidden: [] },
  ])('at $size width shows $shown whole and folds $hidden', async ({ width, shown, hidden }) => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(width);
    day([{ ...standup, start: 9 * 60 }, call, lesson]);
    for (const title of shown) {
      expect(screen.getByRole('button', { name: new RegExp(`^${title}, Alex`) })).toBeVisible();
      expect(screen.getByText(new RegExp(`^${title}`))).toBeVisible();
    }
    if (hidden.length === 0) {
      expect(screen.queryByRole('button', { name: /more for/ })).toBeNull();
    } else {
      await userEvent.click(
        screen.getByRole('button', { name: `${String(hidden.length)} more for Alex` }),
      );
      for (const title of hidden) expect(await screen.findByText(title)).toBeVisible();
    }
    vi.restoreAllMocks();
  });
});

describe("an event's name", () => {
  it.each([
    { events: [standup], name: 'Team stand-up, Alex, 9:00 AM to 10:00 AM' },
    { events: [lunch], name: 'Lunch, Alex, 12:00 PM to 1:00 PM' },
  ])('is $name, whatever its block shows', ({ events, name }) => {
    day(events);
    expect(screen.getByRole('button', { name })).toBeVisible();
  });
});

describe('the time now', () => {
  it.each([
    { now: 14 * 60 + 40, pill: '2:40' },
    { now: 9 * 60 + 5, pill: '9:05' },
    { now: 15 * 60, pill: '3' },
  ])('at $now minutes is written once, in the pill: $pill', ({ now, pill }) => {
    renderUi(
      <DaySchedule
        date="2026-12-14"
        fromHour={7}
        toHour={21}
        now={now}
        people={[
          { id: 1, name: 'Alex', color: 'blue', events: [] },
          { id: 2, name: 'Jo', color: 'pink', events: [] },
        ]}
      />,
    );
    expect(screen.getAllByText(pill).length).toBeGreaterThanOrEqual(1);
    // The other column carries the line on without a second time.
    expect(
      document.querySelectorAll('.mantine-DayView-currentTimeIndicatorTimeBubble'),
    ).toHaveLength(1);
  });

  it.each([
    { title: 'Team stand-up', isPast: true },
    { title: 'Lunch', isPast: true },
    { title: 'Swim', isPast: false },
  ])('draws $title quieter when it is over: $isPast', ({ title, isPast }) => {
    renderUi(
      <DaySchedule
        date="2026-12-14"
        fromHour={7}
        toHour={21}
        now={14 * 60 + 40}
        onPick={() => undefined}
        people={[
          {
            id: 1,
            name: 'Alex',
            color: 'blue',
            events: [standup, lunch, event('s', 'Swim', 16 * 60, 17 * 60)],
          },
        ]}
      />,
    );
    const block = screen.getByRole('button', { name: new RegExp(title) });
    if (isPast) expect(block).toHaveAttribute('data-past');
    else expect(block).not.toHaveAttribute('data-past');
  });
});

describe('an empty hour', () => {
  it.each([
    { slot: 0, minutes: 7 * 60 },
    { slot: 1, minutes: 8 * 60 },
    { slot: 6, minutes: 13 * 60 },
  ])('slot $slot adds at $minutes minutes', async ({ slot, minutes }) => {
    const onAdd = vi.fn();
    renderUi(
      <DaySchedule
        date="2026-12-14"
        fromHour={7}
        toHour={21}
        onAdd={onAdd}
        people={[{ id: 1, name: 'Alex', color: 'blue', events: [] }]}
      />,
    );
    const slots = document.querySelectorAll<HTMLElement>('[data-slot]');
    const target = slots[slot];
    if (!target) throw new Error(`no slot ${String(slot)}`);
    await userEvent.click(target);
    expect(onAdd).toHaveBeenCalledWith(minutes);
  });

  it.each([
    { from: 0, key: '{ArrowDown}', to: 1 },
    { from: 1, key: '{ArrowUp}', to: 0 },
    { from: 0, key: '{ArrowUp}', to: 0 },
  ])('$key from hour $from goes to hour $to', async ({ from, key, to }) => {
    renderUi(
      <DaySchedule
        date="2026-12-14"
        fromHour={7}
        toHour={21}
        onAdd={vi.fn()}
        people={[{ id: 1, name: 'Alex', color: 'blue', events: [] }]}
      />,
    );
    const slots = document.querySelectorAll<HTMLElement>('[data-slot]');
    slots[from]?.focus();
    await userEvent.keyboard(key);
    expect(slots[to]).toHaveFocus();
  });
});

describe('the hours', () => {
  it.each([
    { root: 16, room: 140, hour: '20px', why: 'the floor, 1.25 rem' },
    { root: 16, room: 700, hour: '50px', why: 'the room shared out' },
    { root: 16, room: 2000, hour: '72px', why: 'the ceiling, 4.5 rem' },
    { root: 23, room: 140, column: 178, hour: '28.75px', why: 'the wall at 2560: the floor' },
    {
      root: 23,
      room: 700,
      column: 178,
      hour: '50px',
      why: 'the wall at 2560: in px, not scaled again',
    },
    { root: 23, room: 2000, column: 178, hour: '103.5px', why: 'the wall at 2560: the ceiling' },
    {
      root: 16,
      room: 140,
      column: 70,
      hour: '54.4px',
      why: 'a narrow column: the taller floor, 3.4 rem',
    },
    {
      root: 16,
      room: 2000,
      column: 70,
      hour: '72px',
      why: 'a narrow column with room: the ceiling',
    },
    {
      root: 16,
      room: 140,
      column: 70,
      first: 100,
      hour: '54.4px',
      why: 'narrow lanes beside a first column wider for its hours: the taller floor',
    },
  ])(
    'at a $root px root, in a box $room high, are $hour: $why',
    ({ root, room, hour, column = 300, first = column }) => {
      document.documentElement.style.fontSize = `${String(root)}px`;
      vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function (
        this: HTMLElement,
      ) {
        return this.parentElement?.matches('[data-person]:first-child') === true ? first : column;
      });
      vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(room);
      day([standup]);
      const view = document.querySelector<HTMLElement>('[data-day]');
      expect(view?.style.getPropertyValue('--day-view-slot-height')).toBe(hour);
      vi.restoreAllMocks();
      document.documentElement.style.fontSize = '';
    },
  );
});

const box = () => document.querySelector<HTMLElement>('[data-person]')?.parentElement;

describe('at the floor the hours scroll', () => {
  it.each([
    { now: 10 * 60, top: 40, why: 'an hour before 10 AM' },
    { now: 7 * 60 + 30, top: 0, why: 'the top, the day has just begun' },
    { now: undefined, top: 0, why: 'the top, on another day' },
    { now: 15 * 60, top: 140, why: 'an hour before 3 PM' },
    { now: 15 * 60, column: 70, top: 380.8, why: "an hour before 3 PM, in a phone's narrow lanes" },
  ])('starting at $top: $why', ({ now, top, column = 300 }) => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(column);
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(100);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(600);
    renderUi(
      <DaySchedule
        date="2026-12-14"
        fromHour={7}
        toHour={21}
        {...(now !== undefined && { now })}
        people={[{ id: 1, name: 'Alex', color: 'blue', events: [standup] }]}
      />,
    );
    const root = box();
    expect(root?.scrollTop).toBe(top);
    // More below: "Later" says so, and the names stay above the hours.
    expect(screen.getByRole('button', { name: /^Later/ })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Alex' })).toBeVisible();
    vi.restoreAllMocks();
  });

  it.each([
    { scrolled: 200, isMore: true },
    { scrolled: 500, isMore: false },
  ])('scrolled to $scrolled, "Later" shows at the foot: $isMore', ({ scrolled, isMore }) => {
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(100);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(600);
    day([standup]);
    const root = box();
    if (!root) throw new Error('no schedule');
    root.scrollTop = scrolled;
    fireEvent.scroll(root);
    if (isMore) expect(screen.getByRole('button', { name: /^Later/ })).toBeVisible();
    else expect(screen.queryByRole('button', { name: /^Later/ })).toBeNull();
    vi.restoreAllMocks();
  });
});

describe('a word too wide for its column', () => {
  it.each([
    { wide: 0, tall: 0, isDots: false, isBare: false },
    { wide: 40, tall: 0, isDots: true, isBare: false },
    { wide: 40, tall: 30, isDots: false, isBare: true },
  ])(
    '$wide px over, $tall px too tall: dots $isDots, a plain block $isBare',
    ({ wide, tall, isDots, isBare }) => {
      vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(100);
      vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(100);
      vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function scrolled(
        this: HTMLElement,
      ) {
        return this.dataset['eventId'] === undefined ? 100 : 100 + tall;
      });
      vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(function scrolled(
        this: HTMLElement,
      ) {
        return this.dataset['words'] === undefined ? 100 : 100 + wide;
      });
      day([standup]);
      // The block stays at its time, named whole, and nothing is counted.
      const block = screen.getByRole('button', {
        name: 'Team stand-up, Alex, 9:00 AM to 10:00 AM',
      });
      expect(block).toBeVisible();
      expect(screen.queryByRole('button', { name: /more for/ })).toBeNull();
      const words = within(block).queryByText('Team stand-up');
      if (isBare) expect(words).toBeNull();
      else expect(words).toBeVisible();
      expect(words?.hasAttribute('data-dots') ?? false).toBe(isDots);
      if (isBare) expect(block).toHaveAttribute('data-bare');
      else expect(block).not.toHaveAttribute('data-bare');
      vi.restoreAllMocks();
    },
  );
});

describe('a title and its time in a narrow column', () => {
  it('wraps the title and writes the start time under it when "9:00 to 10:00" does not fit', () => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(100);
    vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(function scrolled(
      this: HTMLElement,
    ) {
      return this.dataset['words'] !== undefined && this.textContent.includes(' to ') ? 140 : 100;
    });
    day([standup]);
    const block = screen.getByRole('button', { name: 'Team stand-up, Alex, 9:00 AM to 10:00 AM' });
    expect(block).not.toHaveAttribute('data-bare');
    expect(within(block).getByText('Team stand-up')).toBeVisible();
    expect(within(block).getByText('9:00')).toBeVisible();
    expect(within(block).queryByText(/ to /)).toBeNull();
    vi.restoreAllMocks();
  });
});

/*
jsdom has no layout: the box is 100 tall holding 600, and an hour is 20, so the
the stand-up (9) and lunch (12) are below the first screen.
*/
describe('hours out of sight in a day that scrolls', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each([
    { scrolled: 0, earlier: null, later: 'Later, 2 events' },
    { scrolled: 200, earlier: 'Earlier, 2 events', later: 'Later' },
    { scrolled: 500, earlier: 'Earlier, 3 events', later: null },
    { scrolled: 1, earlier: null, later: 'Later, 2 events' },
    { scrolled: 5, earlier: 'Earlier', later: 'Later, 2 events' },
  ])(
    'scrolled to $scrolled shows $earlier above and $later below',
    ({ scrolled, earlier, later }) => {
      vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(100);
      vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(600);
      day([standup, event('e', 'Early walk', 7 * 60, 8 * 60), lunch]);
      const root = box();
      if (!root) throw new Error('no schedule');
      root.scrollTop = scrolled;
      fireEvent.scroll(root);
      for (const [name, shown] of [
        [/^Earlier/, earlier],
        [/^Later/, later],
      ] as const) {
        if (shown) expect(screen.getByRole('button', { name: shown })).toBeVisible();
        else expect(screen.queryByRole('button', { name })).toBeNull();
      }
    },
  );

  it('scrolls to the top and the foot when pressed', async () => {
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(100);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(600);
    const scrollTo = vi.fn();
    HTMLElement.prototype.scrollTo = scrollTo;
    day([standup]);
    const root = box();
    if (!root) throw new Error('no schedule');
    root.scrollTop = 200;
    fireEvent.scroll(root);
    await userEvent.click(screen.getByRole('button', { name: /^Earlier/ }));
    await userEvent.click(screen.getByRole('button', { name: /^Later/ }));
    expect(scrollTo).toHaveBeenNthCalledWith(1, { top: 0, behavior: 'instant' });
    expect(scrollTo).toHaveBeenNthCalledWith(2, { top: 600, behavior: 'instant' });
  });
});
