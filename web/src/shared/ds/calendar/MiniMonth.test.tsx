import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MiniMonth } from './MiniMonth';

const week = { from: '2026-12-22', to: '2026-12-28' };

describe('MiniMonth', () => {
  it.each([
    { month: '2026-12-01', today: '2026-12-22', name: 'December 2026', ringed: ['22'] },
    { month: '2027-01-01', today: '2026-12-22', name: 'January 2027', ringed: [] },
    { month: '2027-01-01', today: '2027-01-05', name: 'January 2027', ringed: ['5'] },
  ])('names $name and rings $ringed', ({ month, today, name, ringed }) => {
    renderUi(<MiniMonth month={month} today={today} week={week} marked={[]} onStep={vi.fn()} />);
    expect(screen.getByText(name)).toBeVisible();
    expect(
      screen
        .getAllByText(/^\d+$/)
        .filter((each) => each.getAttribute('aria-current') === 'date')
        .map((each) => each.textContent),
    ).toEqual(ringed);
  });

  it('names each day letter in words, with no tooltip to depend on', () => {
    renderUi(
      <MiniMonth month="2026-12-01" today="2026-12-22" week={week} marked={[]} onStep={vi.fn()} />,
    );
    for (const day of [
      'Monday',
      'Tuesday',
      'Wednesday',
      'Thursday',
      'Friday',
      'Saturday',
      'Sunday',
    ]) {
      expect(screen.getByText(day)).toBeInTheDocument();
      expect(screen.queryByTitle(day)).toBeNull();
    }
  });

  it.each([
    { button: 'Last month', by: -1 },
    { button: 'Next month', by: 1 },
  ])('$button steps by $by', async ({ button, by }) => {
    const onStep = vi.fn();
    renderUi(
      <MiniMonth month="2026-12-01" today="2026-12-22" week={week} marked={[]} onStep={onStep} />,
    );
    await userEvent.click(screen.getByRole('button', { name: button }));
    expect(onStep).toHaveBeenCalledWith(by);
  });
});
