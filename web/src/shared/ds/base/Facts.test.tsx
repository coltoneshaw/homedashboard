import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Facts } from './Facts';

describe('Facts', () => {
  it.each([
    { facts: [{ name: 'Pillar', value: 'Physical' }], terms: ['Pillar'], values: ['Physical'] },
    {
      facts: [
        { name: 'Run', value: '3.1 mi' },
        { name: 'Last week', value: '4 of 5' },
      ],
      terms: ['Run', 'Last week'],
      values: ['3.1 mi', '4 of 5'],
    },
  ])('lists $terms as names with their values', ({ facts, terms, values }) => {
    renderUi(<Facts label="The year" facts={facts} />);
    expect(screen.getAllByRole('term').map((term) => term.textContent)).toEqual(terms);
    expect(screen.getAllByRole('definition').map((value) => value.textContent)).toEqual(values);
  });

  it('draws nothing without facts', () => {
    const { container } = renderUi(<Facts label="The year" facts={[]} />);
    expect(container.querySelector('dl')).toBeNull();
  });
});
