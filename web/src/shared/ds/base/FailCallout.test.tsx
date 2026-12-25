import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { FailCallout } from './FailCallout';

describe('FailCallout', () => {
  it.each([
    { name: 'nothing', error: null },
    { name: 'undefined', error: undefined },
    { name: 'an empty sentence', error: '' },
  ])('draws nothing for $name', ({ error }) => {
    renderUi(<FailCallout error={error} />);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it.each([
    { name: 'a sentence', error: 'That name is taken.' },
    { name: 'an error', error: new Error('That name is taken.') },
  ])('shows the title and the sentence for $name', ({ error }) => {
    renderUi(<FailCallout error={error} />);
    const alert = screen.getByRole('alert');
    expect(alert).toHaveTextContent('That did not work');
    expect(alert).toHaveTextContent('That name is taken.');
  });

  it('shows the title alone for an error without a sentence', () => {
    const blank = new Error('placeholder');
    blank.message = '';
    renderUi(<FailCallout error={blank} />);
    expect(screen.getByRole('alert')).toHaveTextContent(/^That did not work$/);
  });
});
