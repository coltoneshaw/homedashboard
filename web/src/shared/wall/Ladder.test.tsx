import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { vizCell } from '@/test/wireFixtures';
import { Ladder } from './Ladder';

const cells = [
  vizCell({ label: 'W1', state: 'done', height: 30 }),
  vizCell({ label: 'W2', state: 'done', height: 45 }),
  vizCell({ label: 'W3', state: 'current', height: 60 }),
  vizCell({ label: 'W4', state: 'upcoming', height: 100 }),
];

describe('Ladder', () => {
  it('says how many steps are done', () => {
    renderUi(<Ladder cells={cells} size="card" personColor="#9ec9ff" />);
    const ladder = screen.getByRole('img', { name: '2 of 4 steps done' });
    expect(ladder).not.toHaveTextContent('W1');
  });

  it("writes each step's label under its bar on the chart", () => {
    renderUi(<Ladder cells={cells} size="chart" showLabels />);
    expect(screen.getByRole('img', { name: '2 of 4 steps done' })).toHaveTextContent('W1W2W3W4');
  });

  it('draws each bar as tall as the server says', () => {
    renderUi(<Ladder cells={cells} size="chart" showLabels />);
    const bar = screen.getByText('W3').previousElementSibling?.firstElementChild;
    expect(bar).toHaveStyle({ height: '60%' });
  });
});
