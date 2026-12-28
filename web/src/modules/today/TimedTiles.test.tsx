import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { leaveTime, personList, planItem, tomorrowPlan } from '@/test/wireFixtures';
import { LeaveTimes, TomorrowsPlan } from './TimedTiles';

// The household clock stands at 10:05 on Monday 14 December 2026 (Chicago).
const at = (hhmm: string) => `2026-12-14T${hhmm}:00-06:00`;

describe('LeaveTimes', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('shows each person with their time and how long is left on the household clock', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /today/leave-times': () => ({
        leaveTimes: [
          leaveTime({ personId: 3, start: at('10:40'), title: 'School' }),
          leaveTime({ personId: 2, start: at('11:20'), title: 'School' }),
          leaveTime({ personId: 1, start: at('09:00'), title: 'Dentist' }),
        ],
      }),
    });
    renderUi(<LeaveTimes />);
    expect(await screen.findByText('Fi')).toBeVisible();
    expect(screen.getByText('in 35 min')).toBeVisible();
    expect(screen.getByText('10:40 AM')).toBeVisible();
    expect(screen.getByText('in 1 h 15 min')).toBeVisible();
    expect(screen.getByText('9:00 AM')).toBeVisible();
    expect(screen.queryByText('in -65 min')).toBeNull();
  });

  it('shows only the whole rows its tile holds and counts the rest', async () => {
    fitLayout(2 * fitRow + fitGap + fitLine);
    stubApi({
      'GET /people': () => personList(),
      'GET /today/leave-times': () => ({
        leaveTimes: [
          leaveTime({ personId: 1, start: at('09:00'), title: 'A' }),
          leaveTime({ personId: 2, start: at('09:10'), title: 'B' }),
          leaveTime({ personId: 3, start: at('09:20'), title: 'C' }),
        ],
      }),
    });
    renderUi(<LeaveTimes />);
    expect(await screen.findByText('9:00 AM')).toBeVisible();
    expect(screen.getByRole('list', { name: 'Leave times' })).toBeVisible();
    expect(screen.getByText('9:10 AM')).toBeVisible();
    expect(screen.queryByText('9:20 AM')).toBeNull();
    expect(screen.getByText('+1 more')).toBeVisible();
  });

  it('says nobody leaves early when the server has no leave times', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /today/leave-times': () => ({ leaveTimes: [] }),
    });
    renderUi(<LeaveTimes />);
    expect(await screen.findByText('Nobody leaves early today')).toBeVisible();
  });

  it('says it is loading, then that it did not load', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /today/leave-times': () => refuse(500, 'Leave times are down'),
    });
    renderUi(<LeaveTimes />);
    expect(screen.getByText('Loading')).toBeVisible();
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});

const hourItem = (hour: number, title: string) =>
  planItem({ start: `2026-12-15T${String(hour).padStart(2, '0')}:00:00Z`, title });

describe('TomorrowsPlan', () => {
  it('lists tomorrow with times, all-day first, and how many more', async () => {
    stubApi({
      'GET /today/tomorrow': () =>
        tomorrowPlan({
          date: '2026-12-15',
          items: [
            planItem({
              start: '2026-12-15T06:00:00Z',
              isAllDay: true,
              title: 'Nana visits',
              personIds: [1],
            }),
            planItem({
              start: '2026-12-15T14:00:00Z',
              isAllDay: false,
              title: 'School run',
              personIds: [2],
            }),
            planItem({
              start: '2026-12-15T21:30:00Z',
              isAllDay: false,
              title: 'Swimming',
              personIds: [3],
            }),
          ],
          more: 2,
        }),
    });
    renderUi(<TomorrowsPlan />);
    expect(await screen.findByText('Nana visits')).toBeVisible();
    expect(screen.getByText('All day')).toBeVisible();
    expect(screen.getByText('8:00 AM')).toBeVisible();
    expect(screen.getByText('3:30 PM')).toBeVisible();
    expect(screen.getByText('+2 more')).toBeVisible();
  });

  it('lists every row and keeps the count of the rest from the server', async () => {
    stubApi({
      'GET /today/tomorrow': () =>
        tomorrowPlan({
          date: '2026-12-15',
          items: [
            hourItem(14, 'One'),
            hourItem(15, 'Two'),
            hourItem(16, 'Three'),
            hourItem(17, 'Four'),
            hourItem(18, 'Five'),
          ],
          more: 1,
        }),
    });
    renderUi(<TomorrowsPlan />);
    expect(await screen.findByText('Three')).toBeVisible();
    // jsdom has no layout, so FitList fits every row; which rows fit is FitList's own test.
    expect(screen.getByText('Five')).toBeVisible();
    expect(screen.getByText('+1 more')).toBeVisible();
    // The events sit together at the top, not spread over the tile.
    expect(screen.getByRole('list', { name: "Tomorrow's plan" })).not.toHaveAttribute(
      'data-spread',
      'true',
    );
  });

  it('says nothing is planned', async () => {
    stubApi({
      'GET /today/tomorrow': () => tomorrowPlan(),
    });
    renderUi(<TomorrowsPlan />);
    expect(await screen.findByText('Nothing planned for tomorrow')).toBeVisible();
  });

  it('says it did not load', async () => {
    stubApi({ 'GET /today/tomorrow': () => refuse(500, 'Plan is down') });
    renderUi(<TomorrowsPlan />);
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByText('Plan is down')).toBeVisible();
  });
});
