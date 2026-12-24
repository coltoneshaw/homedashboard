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

  it('draws a long step name whole, in the step bar', () => {
    // That the name is never cut is a browser fact: the 390 and 320 shots show it.
    renderUi(<Steps labels={['Code', 'A very long name of a step']} at={1} />);
    expect(screen.getByText('Step 2 of 2, A very long name of a step')).toBeInTheDocument();
    expect(screen.getAllByText('A very long name of a step').length).toBeGreaterThan(0);
  });
});
