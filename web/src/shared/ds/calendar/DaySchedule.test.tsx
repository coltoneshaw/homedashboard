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

  it('opens the calendar from the line', async () => {
    const onOpen = vi.fn();
    day([standup, dentist], onOpen);
    await userEvent.click(screen.getByRole('button', { name: '+1 more' }));
    expect(onOpen).toHaveBeenCalled();
  });

  it('keeps both side by side where there is no calendar to open', () => {
    day([standup, dentist]);
    expect(screen.getByText(/Team stand-up/)).toBeVisible();
    expect(screen.getByText(/Dentist/)).toBeVisible();
    expect(screen.queryByText(/more$/)).toBeNull();
  });
});
