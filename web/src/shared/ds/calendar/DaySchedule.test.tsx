import { screen } from '@testing-library/react';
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

function day(alexEvents: ReturnType<typeof event>[], onOpen?: () => void) {
  renderUi(
    <DaySchedule
      date="2026-12-14"
      fromHour={7}
      toHour={21}
      people={[
        { id: 1, name: 'Alex', color: 'blue', events: alexEvents },
        { id: 2, name: 'Jo', color: 'pink', events: [] },
      ]}
      {...(onOpen ? { onOpen } : {})}
    />,
  );
}

describe("an overlap in someone's day", () => {
  it.each([
    { events: [standup], more: null },
    { events: [standup, lunch], more: null },
    { events: [standup, dentist], more: '+1 more' },
    { events: [standup, dentist, event('d', 'Call', 9 * 60 + 45, 10 * 60 + 15)], more: '+2 more' },
    { events: [standup, dentist, lunch], more: '+1 more' },
  ])('with $events.length events says $more and keeps the first', ({ events, more }) => {
    day(events, vi.fn());
    expect(screen.getByText(/Team stand-up/)).toBeVisible();
    if (more) expect(screen.getByRole('button', { name: more })).toBeVisible();
    else expect(screen.queryByText(/more$/)).toBeNull();
    if (more && events.length > 1) expect(screen.queryByText(/Dentist/)).toBeNull();
  });

  it.each([
    { events: [standup, dentist], hidden: ['Dentist'] },
    {
      events: [standup, dentist, event('d', 'Call', 9 * 60 + 45, 10 * 60 + 15)],
      hidden: ['Dentist', 'Call'],
    },
  ])('lists what it left out from the line: $hidden', async ({ events, hidden }) => {
    day(events, vi.fn());
    await userEvent.click(screen.getByRole('button', { name: `+${String(hidden.length)} more` }));
    for (const title of hidden) expect(await screen.findByText(title)).toBeVisible();
  });

  it('keeps both side by side where there is no calendar to open', () => {
    day([standup, dentist]);
    expect(screen.getByText(/Team stand-up/)).toBeVisible();
    expect(screen.getByText(/Dentist/)).toBeVisible();
    expect(screen.queryByText(/more$/)).toBeNull();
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
