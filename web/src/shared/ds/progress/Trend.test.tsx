import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { Trend } from './Trend';

const saved = [
  { on: '2026-10-01', value: 0 },
  { on: '2026-11-01', value: 4 },
  { on: '2026-12-01', value: 9 },
];
const due = [
  { on: '2026-10-01', value: 3 },
  { on: '2026-11-01', value: 6 },
  { on: '2026-12-01', value: 9 },
];
const books = (value: number) => `${String(value)} books`;

describe('Trend', () => {
  it('reads out the last real value with its unit', () => {
    renderUi(<Trend values={saved} label="Books read" format={books} />);
    expect(screen.getByRole('img', { name: 'Books read: now 9 books' })).toBeVisible();
    expect(screen.getByText('9 books')).toBeVisible();
  });

  it('draws what had come due as a second series', () => {
    renderUi(<Trend values={saved} due={due} label="Books read" format={books} />);
    expect(
      screen.getByRole('img', { name: 'Books read: now 9 books, 9 books had come due' }),
    ).toBeVisible();
  });

  it('with numbers hidden the axis labels are marks and no figure is read out', () => {
    renderUi(
      <NumbersHiddenContext value={true}>
        <Trend values={saved} due={due} label="Books read" format={books} isDetailed />
      </NumbersHiddenContext>,
    );
    const chart = screen.getByRole('img', { name: 'Books read' });
    expect(chart.textContent).not.toMatch(/\d/);
    expect(chart.getAttribute('aria-label')).not.toMatch(/\d/);
  });

  it('hides the written read-out of a tile when numbers are hidden', () => {
    renderUi(
      <NumbersHiddenContext value={true}>
        <Trend values={saved} label="Books read" format={books} />
      </NumbersHiddenContext>,
    );
    expect(screen.getByRole('img', { name: 'Books read' })).toBeVisible();
    expect(screen.getByRole('img', { name: 'Hidden', hidden: true })).toBeInTheDocument();
    expect(screen.queryByText('9 books')).not.toBeInTheDocument();
  });

  it('still charts percentages for a caller that gives none of the new props', () => {
    renderUi(
      <Trend
        points={[
          { label: 'Oct', value: 20 },
          { label: 'Nov', value: 45 },
        ]}
        label="Saving up"
      />,
    );
    expect(screen.getByRole('img', { name: 'Saving up: now 45 percent' })).toBeVisible();
    expect(screen.getByText('45%')).toBeVisible();
  });
  const months = [
    { label: 'Oct', value: 20, beside: 30 },
    { label: 'Nov', value: 45, beside: 60 },
  ];

  it.each([
    { name: 'with labels under', extra: { isAxis: true }, readOut: false },
    { name: 'with its own domain', extra: { domain: [10, 50] as const }, readOut: true },
    { name: 'with a line beside', extra: { beside: 'Even pace', isAxis: true }, readOut: false },
  ])('a percent chart $name keeps its name', ({ extra, readOut }) => {
    renderUi(<Trend points={months} label="Saving up" {...extra} />);
    expect(screen.getByRole('img', { name: 'Saving up: now 45 percent' })).toBeVisible();
    expect(screen.queryByText('45%') !== null).toBe(readOut);
  });

  it('with numbers hidden the marks up the side are marks, never a figure', () => {
    renderUi(
      <NumbersHiddenContext value={true}>
        <Trend
          points={months}
          label="Spent"
          isAxis
          yTicks={{ at: [0, 50, 100], write: (percent) => `${String(percent * 4)} dollars` }}
        />
      </NumbersHiddenContext>,
    );
    const chart = screen.getByRole('img', { name: 'Spent: now 45 percent' });
    expect(chart.textContent).not.toContain('dollars');
  });
});
