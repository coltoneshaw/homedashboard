import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { CountStrip } from './CountStrip';

const jobs = [
  { tone: 'good', count: 5, label: 'done' },
  { tone: 'attention', count: 2, label: 'late' },
  { tone: 'plain', count: 3, label: 'to do' },
] as const;

function segmentsIn(strip: HTMLElement) {
  return strip.querySelectorAll('[data-tone]');
}

describe('CountStrip', () => {
  it('reads out each count with its label', () => {
    renderUi(<CountStrip label="Jobs this week" counts={jobs} />);
    const strip = screen.getByRole('img', { name: 'Jobs this week: 5 done, 2 late, 3 to do' });
    expect(strip).toBeVisible();
    expect(strip).toHaveTextContent('5 done · 2 late · 3 to do');
    expect(segmentsIn(strip)).toHaveLength(3);
  });

  it('draws no segment for a count of zero', () => {
    renderUi(
      <CountStrip
        label="Jobs this week"
        counts={[
          { tone: 'good', count: 5, label: 'done' },
          { tone: 'attention', count: 0, label: 'late' },
          { tone: 'plain', count: 3, label: 'to do' },
        ]}
      />,
    );
    const strip = screen.getByRole('img', { name: 'Jobs this week: 5 done, 3 to do' });
    expect(segmentsIn(strip)).toHaveLength(2);
    expect(strip).toHaveTextContent('5 done · 3 to do');
    expect(screen.queryByText(/late/)).not.toBeInTheDocument();
  });

  it('draws an empty strip when everything is zero', () => {
    renderUi(
      <CountStrip label="Jobs this week" counts={jobs.map((count) => ({ ...count, count: 0 }))} />,
    );
    const strip = screen.getByRole('img', { name: 'Jobs this week' });
    expect(segmentsIn(strip)).toHaveLength(0);
    expect(strip).toHaveTextContent('');
  });

  it('hides its counts when numbers are hidden', () => {
    renderUi(
      <NumbersHiddenContext value={true}>
        <CountStrip label="Jobs this week" counts={jobs} />
      </NumbersHiddenContext>,
    );
    const strip = screen.getByRole('img', { name: 'Jobs this week: done, late, to do' });
    expect(strip.textContent).not.toMatch(/\d/);
    expect(screen.queryByText(/\d/)).not.toBeInTheDocument();
    expect(strip.getAttribute('aria-label')).not.toMatch(/\d/);
    expect(strip).toHaveTextContent('done · late · to do');
    // A share is not a figure: the segments keep their widths.
    expect(segmentsIn(strip)).toHaveLength(3);
  });
});
