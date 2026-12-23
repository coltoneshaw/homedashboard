import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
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
    expect(within(dialog).getByText('9:30 to 10:30')).toBeVisible();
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
    { events: [standup], name: 'Team stand-up, Alex, 9:00 to 10:00' },
    { events: [lunch], name: 'Lunch, Alex, 12:00 to 1:00' },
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
    const slots = document.querySelectorAll<HTMLElement>('.mantine-DayView-dayViewSlot');
    const target = slots[slot];
    if (!target) throw new Error(`no slot ${String(slot)}`);
    await userEvent.click(target);
    expect(onAdd).toHaveBeenCalledWith(minutes);
  });
});

describe('the hours', () => {
  it.each([
    { room: 140, hour: '20px', why: 'the floor' },
    { room: 700, hour: '50px', why: 'the room shared out' },
    { room: 2000, hour: '72px', why: 'the ceiling' },
  ])('in a box $room high are $hour each: $why', ({ room, hour }) => {
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(room);
    day([standup]);
    const view = document.querySelector<HTMLElement>('.mantine-DayView-dayView');
    expect(view?.style.getPropertyValue('--day-view-slot-height')).toBe(hour);
    vi.restoreAllMocks();
  });
});

describe('a word too wide for its column', () => {
  it.each([
    { wide: 0, more: null },
    { wide: 40, more: '1 more for Alex' },
  ])('$wide px over goes to the count: $more', ({ wide, more }) => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(100);
    vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(function scrolled(
      this: HTMLElement,
    ) {
      return this.dataset['words'] === undefined ? 100 : 100 + wide;
    });
    day([standup]);
    if (more) expect(screen.getByRole('button', { name: more })).toBeVisible();
    else expect(screen.getByText('Team stand-up')).toBeVisible();
    vi.restoreAllMocks();
  });
});
