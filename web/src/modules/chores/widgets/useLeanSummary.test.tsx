import { act, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { useLeanSummary } from './useLeanSummary';

function Probe({ jobs, rows }: { jobs: number; rows: number }) {
  const { reference, isLean } = useLeanSummary(jobs);
  return (
    <div ref={reference}>
      <div role="list">
        {Array.from({ length: rows }, (_, index) => (
          <div key={index} role="listitem">
            row
          </div>
        ))}
      </div>
      <p>{isLean ? 'lean' : 'full'}</p>
    </div>
  );
}

describe('useLeanSummary', () => {
  it.each([
    { jobs: 3, rows: 3, says: 'full' },
    { jobs: 3, rows: 1, says: 'lean' },
  ])('with $rows of $jobs rows it is $says', ({ jobs, rows, says }) => {
    render(<Probe jobs={jobs} rows={rows} />);
    expect(screen.getByText(says)).toBeInTheDocument();
  });

  it('goes lean when rows are lost, and full again on a resize', async () => {
    const { rerender } = render(<Probe jobs={3} rows={3} />);
    expect(screen.getByText('full')).toBeInTheDocument();
    rerender(<Probe jobs={3} rows={1} />);
    expect(await screen.findByText('lean')).toBeInTheDocument();
    rerender(<Probe jobs={3} rows={3} />);
    act(() => {
      dispatchEvent(new Event('resize'));
    });
    expect(await screen.findByText('full')).toBeInTheDocument();
  });
});
