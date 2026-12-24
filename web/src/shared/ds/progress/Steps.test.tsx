import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Steps } from './Steps';

const labels = ['Code', 'Household', 'You', 'Family', 'This screen'];

describe('Steps', () => {
  it.each([
    { at: 0, spoken: 'Step 1 of 5, Code' },
    { at: 1, spoken: 'Step 2 of 5, Household' },
    { at: 4, spoken: 'Step 5 of 5, This screen' },
  ])('is read out as $spoken', ({ at, spoken }) => {
    renderUi(<Steps labels={labels} at={at} />);
    expect(screen.getByText(spoken)).toBeInTheDocument();
  });

  it('is not a tab list', () => {
    renderUi(<Steps labels={labels} at={1} />);
    expect(screen.queryByRole('tablist')).toBeNull();
    expect(screen.queryByRole('button')).toBeNull();
  });
});
