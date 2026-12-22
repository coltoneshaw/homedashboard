import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DesignPage } from './DesignPage';

describe('DesignPage', () => {
  it('documents each part with what it is for', () => {
    renderUi(<DesignPage />, { route: '/design' });
    for (const name of [
      'DaySchedule',
      'WeekStrip',
      'MonthGrid',
      'TickRow',
      'RowList',
      'ViewSwitcher and PeriodNav',
      'CategoryBars',
      'SpendCalendar',
      'PaceBar',
      'Ladder',
      'Dock',
    ]) {
      expect(screen.getByRole('heading', { name })).toBeVisible();
    }
    expect(screen.getAllByRole('img', { name: 'Read 20 books: 12 of 20' })).toHaveLength(3);
    expect(
      screen.getAllByRole('img', { name: 'Half marathon training: step 2 of 7' }),
    ).toHaveLength(2);
  });

  it('ticks a row', async () => {
    renderUi(<DesignPage />, { route: '/design' });
    const row = screen.getByRole('checkbox', { name: 'Take out the bins' });
    await userEvent.click(row);
    expect(row).toBeChecked();
  });
});
