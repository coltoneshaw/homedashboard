import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DesignPage } from './DesignPage';
import { TileStatesMockup } from './mockups/TileStatesMockup';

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
    expect(screen.getAllByRole('img', { name: 'Read 20 books: 12 of 20' })).toHaveLength(2);
    expect(
      screen.getAllByRole('img', { name: 'Half marathon training: step 2 of 7' }),
    ).toHaveLength(1);
  });

  it('ticks a row', async () => {
    renderUi(<DesignPage />, { route: '/design' });
    const row = screen.getByRole('checkbox', { name: 'Take out the bins' });
    await userEvent.click(row);
    expect(row).toBeChecked();
  });

  it('does not say its content is sample', () => {
    const { container } = renderUi(<DesignPage />, { route: '/design' });
    expect(container).not.toHaveTextContent(/sample/i);
    expect(container.querySelector('[aria-label*="ample" i]')).toBeNull();
    expect(screen.getByText('Nothing is connected yet')).toBeVisible();
  });

  it('says nothing of sample on the tile states mockup', () => {
    const { container } = renderUi(<TileStatesMockup />, { route: '/design/mockups/tile-states' });
    expect(container).not.toHaveTextContent(/sample/i);
  });
});
