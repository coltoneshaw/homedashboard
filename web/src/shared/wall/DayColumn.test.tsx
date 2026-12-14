import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DayColumn } from './DayColumn';
import { DinnerCard } from './DinnerCard';

describe('DayColumn', () => {
  it('heads the day with its name and number, and shows its lines and footer', () => {
    renderUi(
      <DayColumn weekday="Tue" dayNumber={15} footer={<DinnerCard title="Tacos" planned />}>
        <p>Swim lesson</p>
      </DayColumn>,
    );
    expect(screen.getByRole('heading', { level: 3, name: 'Tue 15' })).toBeInTheDocument();
    expect(screen.getByText('Swim lesson')).toBeInTheDocument();
    expect(screen.getByText('Tacos')).toBeInTheDocument();
    expect(screen.queryByText('Today')).not.toBeInTheDocument();
  });

  it('marks today', () => {
    renderUi(<DayColumn weekday="Mon" dayNumber={14} today />);
    expect(screen.getByText('Today')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: /Mon 14/ }).closest('section')).toHaveAttribute(
      'aria-current',
      'date',
    );
  });
});
