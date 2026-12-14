import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Countdown } from './Countdown';

describe('Countdown', () => {
  it('shows the number and what it counts', () => {
    renderUi(<Countdown value="11" unit="sleeps" />);
    expect(screen.getByText('11')).toBeInTheDocument();
    expect(screen.getByText('sleeps')).toBeInTheDocument();
  });

  it('shows a line beside it', () => {
    renderUi(<Countdown value="1" unit="sleep" side="Still to do: wrap presents" size="big" />);
    expect(screen.getByText('Still to do: wrap presents')).toBeInTheDocument();
  });
});
