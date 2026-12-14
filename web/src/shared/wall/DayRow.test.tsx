import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { goalViz } from '@/test/wireFixtures';
import { DayRow } from './DayRow';

describe('DayRow', () => {
  it('names each day and says what is done and what is planned', () => {
    renderUi(<DayRow cells={goalViz().cells} personColor="#9ec9ff" />);
    expect(screen.getByRole('img', { name: 'Monday, done' })).toHaveTextContent('M');
    expect(screen.getByRole('img', { name: 'Tuesday' })).toHaveTextContent('T');
    expect(screen.getByRole('img', { name: 'Wednesday, planned' })).toHaveTextContent('W');
    expect(screen.getAllByRole('img')).toHaveLength(7);
  });

  it('makes each day a button when a day can be logged', async () => {
    const onToggle = vi.fn();
    renderUi(<DayRow cells={goalViz().cells} onToggle={onToggle} />);
    expect(screen.getByRole('button', { name: 'Monday, done' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await userEvent.click(screen.getByRole('button', { name: 'Thursday' }));
    expect(onToggle).toHaveBeenCalledWith(3);
  });
});
