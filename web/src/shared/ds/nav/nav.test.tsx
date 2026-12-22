import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { PeriodLabel } from './PeriodLabel';
import { PeriodNav } from './PeriodNav';
import { ViewSwitcher } from './ViewSwitcher';

const options = [
  { value: 'today', label: 'Today' },
  { value: 'week', label: 'Week' },
  { value: 'month', label: 'Month' },
] as const;

function Switcher() {
  const [view, setView] = useState<'today' | 'week' | 'month'>('week');
  return <ViewSwitcher label="Calendar view" options={options} value={view} onChange={setView} />;
}

describe('ViewSwitcher', () => {
  it('shows the chosen view and changes it', async () => {
    renderUi(<Switcher />);
    expect(screen.getByRole('radio', { name: 'Week' })).toBeChecked();
    await userEvent.click(screen.getByText('Month'));
    expect(screen.getByRole('radio', { name: 'Month' })).toBeChecked();
  });

  it('moves with the arrow keys', async () => {
    renderUi(<Switcher />);
    screen.getByRole('radio', { name: 'Week' }).focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('radio', { name: 'Month' })).toBeChecked();
  });

  it('is named for a screen reader', () => {
    renderUi(<Switcher />);
    expect(screen.getByRole('radiogroup', { name: 'Calendar view' })).toBeVisible();
  });
});

const setup = (isOnToday = false) => {
  const handlers = { onBack: vi.fn(), onToday: vi.fn(), onForward: vi.fn() };
  renderUi(
    <PeriodNav
      {...handlers}
      backLabel="Previous week"
      forwardLabel="Next week"
      isOnToday={isOnToday}
    />,
  );
  return handlers;
};

describe('PeriodNav', () => {
  it('calls back, today and forward', async () => {
    const handlers = setup();
    await userEvent.click(screen.getByRole('button', { name: 'Previous week' }));
    await userEvent.click(screen.getByRole('button', { name: 'Today' }));
    await userEvent.click(screen.getByRole('button', { name: 'Next week' }));
    expect(handlers.onBack).toHaveBeenCalledOnce();
    expect(handlers.onToday).toHaveBeenCalledOnce();
    expect(handlers.onForward).toHaveBeenCalledOnce();
  });

  it('works from the keyboard', async () => {
    const handlers = setup();
    await userEvent.tab();
    await userEvent.keyboard('{Enter}');
    expect(handlers.onBack).toHaveBeenCalledOnce();
  });

  it('has nowhere to go for Today when already there', () => {
    setup(true);
    expect(screen.getByRole('button', { name: 'Today' })).toBeDisabled();
  });
});

describe('PeriodLabel', () => {
  it('says which period', () => {
    renderUi(<PeriodLabel>December 2026</PeriodLabel>);
    expect(screen.getByRole('status')).toHaveTextContent('December 2026');
  });
});
