import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { vizCell } from '@/test/wireFixtures';
import { MonthRow } from './MonthRow';

describe('MonthRow', () => {
  it('shows a letter per month and says how many counted', () => {
    const cells = [
      vizCell({ label: 'J', state: 'yes' }),
      vizCell({ label: 'F', state: 'yes' }),
      vizCell({ label: 'M', state: 'no' }),
      vizCell({ label: 'A', state: 'now' }),
      vizCell({ label: 'M', state: 'soon' }),
      vizCell({ label: 'J', state: 'open' }),
    ];
    renderUi(<MonthRow cells={cells} />);
    const row = screen.getByRole('img', { name: '2 of 6 months' });
    expect(row).toHaveTextContent('JFMAMJ');
  });
});
