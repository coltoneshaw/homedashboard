import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { calendarEvent } from '@/test/wireFixtures';
import { calendarModule } from './module';

describe('CalendarPage', () => {
  it('shows today, the week and the month from the calendar', async () => {
    const asked: string[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': ({ query }) => {
          asked.push(`${query.get('from') ?? ''} to ${query.get('to') ?? ''}`);
          return {
            events: [
              calendarEvent({ id: 'feed-1', title: 'Soccer practice' }),
              calendarEvent({
                id: 'feed-2',
                title: 'Busy',
                isMasked: true,
                isFamily: false,
                personIds: [1],
                start: '2026-12-16T15:30:00Z',
                end: '2026-12-16T16:15:00Z',
                timeLabel: '9:30 to 10:15',
              }),
              calendarEvent({
                id: 'feed-3',
                title: 'Grandma visits',
                isAllDay: true,
                start: '2026-12-18T06:00:00Z',
                end: '2026-12-20T06:00:00Z',
                timeLabel: 'All day',
              }),
            ],
          };
        },
      },
    });
    expect(await screen.findByRole('heading', { name: 'Calendar' })).toBeVisible();
    expect(await screen.findByText('This month')).toBeVisible();
    // Today's practice is in the day, the week and the month.
    const practices = await screen.findAllByText(/Soccer practice/);
    expect(practices.length).toBeGreaterThanOrEqual(3);
    // The week writes a timed event with when it starts.
    expect(screen.getByText('Busy 9:30')).toBeVisible();
    // An all-day visit is on both of its days, in the week and in the month,
    // and not on the day after.
    expect(screen.getAllByText('Grandma visits')).toHaveLength(4);
    // Each view asks for its own days: today, the week from today, the month.
    expect(asked).toEqual(
      expect.arrayContaining([
        '2026-12-14 to 2026-12-14',
        '2026-12-14 to 2026-12-20',
        '2026-12-01 to 2026-12-31',
      ]),
    );
  });

  it('says so when the calendar cannot be read', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => refuse(500, 'internal error') },
    });
    const alerts = await screen.findAllByRole('alert');
    expect(alerts.length).toBeGreaterThan(0);
  });
});
