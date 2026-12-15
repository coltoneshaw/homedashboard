import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { TickRow } from './TickRow';

describe('TickRow', () => {
  it('ticks when the row is tapped', async () => {
    const onChange = vi.fn();
    renderUi(
      <TickRow label="Feed the dogs" detail="Before school" isDone={false} onChange={onChange} />,
    );
    const row = screen.getByRole('checkbox', { name: /Feed the dogs/ });
    expect(row).not.toBeChecked();
    expect(screen.getByText('Before school')).toBeVisible();
    await userEvent.click(row);
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it('shows a done job as checked and un-ticks it', async () => {
    const onChange = vi.fn();
    renderUi(<TickRow label="Make my bed" isDone onChange={onChange} size="lg" />);
    const row = screen.getByRole('checkbox', { name: 'Make my bed' });
    expect(row).toBeChecked();
    await userEvent.click(row);
    expect(onChange).toHaveBeenCalledWith(false);
  });
});
