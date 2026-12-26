import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import { LeaveTimes, TomorrowsPlan } from './TimedTiles';

// The household clock stands at 10:05 on Monday 14 December 2026 (Chicago).
const at = (hhmm: string) => `2026-12-14T${hhmm}:00-06:00`;

describe('LeaveTimes', () => {
  it('shows each person with their time and how long is left on the household clock', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /today/leave-times': () => ({
        leaveTimes: [
          { personId: 3, start: at('10:40'), title: 'School' },
          { personId: 2, start: at('11:20'), title: 'School' },
          { personId: 1, start: at('09:00'), title: 'Dentist' },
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

  it('says nothing is planned', async () => {
    stubApi({
      'GET /today/tomorrow': () => ({ date: '2026-12-15', items: [], more: 0 }),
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
