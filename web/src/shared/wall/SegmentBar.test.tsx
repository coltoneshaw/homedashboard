import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { SegmentBar } from './SegmentBar';

describe('SegmentBar', () => {
  it('reads as how many of how many', () => {
    renderUi(<SegmentBar total={20} filled={12} size="card" fill="dark" />);
    expect(screen.getByRole('img', { name: '12 of 20' })).toBeInTheDocument();
  });

  it('draws one box per step', () => {
    renderUi(<SegmentBar total={3} filled={1} size="slice" fill="dark" />);
    expect(screen.getByRole('img', { name: '1 of 3' }).children).toHaveLength(3);
  });

  it("takes a person's colour and a column count when big", () => {
    renderUi(
      <SegmentBar
        total={20}
        filled={12}
        size="big"
        fill="person"
        personColor="#9be7b8"
        columns={5}
      />,
    );
    const bar = screen.getByRole('img', { name: '12 of 20' });
    expect(bar.style.getPropertyValue('--person')).toBe('#9be7b8');
    expect(bar.style.getPropertyValue('--columns')).toBe('5');
  });

  it('never draws more boxes than read as boxes', () => {
    renderUi(<SegmentBar total={5000} filled={10} size="card" fill="dark" />);
    expect(screen.getByRole('img', { name: '10 of 5000' }).children).toHaveLength(60);
  });
});
