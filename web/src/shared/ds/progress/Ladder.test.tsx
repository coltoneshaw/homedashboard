import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Ladder } from './Ladder';

function stateAt(index: number) {
  if (index < 13) return 'done' as const;
  return index === 13 ? ('now' as const) : ('open' as const);
}

const plan = Array.from({ length: 30 }, (_, index) => ({
  label: `Wk ${String(index + 1)}`,
  height: index + 1,
  state: stateAt(index),
}));

describe('Ladder', () => {
  it('draws twelve steps around now and says how many there are in all', () => {
    renderUi(<Ladder steps={plan} label="Half marathon training" />);
    const ladder = screen.getByRole('img', { name: 'Half marathon training: step 14 of 30' });
    expect(within(ladder).getByText('Wk 14')).toBeVisible();
    expect(within(ladder).getByText('Wk 8')).toBeVisible();
    expect(within(ladder).getByText('Wk 19')).toBeVisible();
    expect(within(ladder).queryByText('Wk 7')).not.toBeInTheDocument();
    expect(within(ladder).queryByText('Wk 20')).not.toBeInTheDocument();
    expect(ladder.children).toHaveLength(12);
  });

  it('marks the steps done and now with more than a color, and leaves open ones bare', () => {
    renderUi(<Ladder steps={plan.slice(12, 16)} label="Marks" />);
    const marked = [...screen.getByRole('img', { name: /Marks/ }).children].map(
      (step) => step.querySelector('svg') !== null,
    );
    // Wk 13 is done, Wk 14 is now, Wk 15 and Wk 16 are open.
    expect(marked).toEqual([true, true, false, false]);
  });

  it('draws every step of a short ladder', () => {
    renderUi(<Ladder steps={plan.slice(0, 5)} label="Learn to ride" />);
    expect(screen.getByRole('img', { name: 'Learn to ride: step 5 of 5' })).toBeVisible();
    expect(screen.getByText('Wk 5')).toBeVisible();
  });

  it('keeps the window at the start and the end of the ladder', () => {
    renderUi(
      <Ladder steps={plan.map((step) => ({ ...step, state: 'open' }))} label="Fresh" window={4} />,
    );
    expect(screen.getByText('Wk 4')).toBeVisible();
    expect(screen.queryByText('Wk 5')).not.toBeInTheDocument();
  });
});
