import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumberStepper } from './NumberStepper';

function Price() {
  const [price, setPrice] = useState(10);
  return (
    <NumberStepper label="Price" value={price} onChange={setPrice} step={5} min={5} max={20} />
  );
}

describe('NumberStepper', () => {
  it('goes up and down in its step', async () => {
    renderUi(<Price />, { theme: 'admin' });
    expect(screen.getByLabelText('Price: 10')).toHaveTextContent('10');

    await userEvent.click(screen.getByRole('button', { name: 'More: Price' }));
    expect(screen.getByLabelText('Price: 15')).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Less: Price' }));
    await userEvent.click(screen.getByRole('button', { name: 'Less: Price' }));
    expect(screen.getByLabelText('Price: 5')).toBeInTheDocument();
  });

  it('stops at its limits', async () => {
    renderUi(<Price />, { theme: 'admin' });
    await userEvent.click(screen.getByRole('button', { name: 'Less: Price' }));
    expect(screen.getByRole('button', { name: 'Less: Price' })).toBeDisabled();

    const more = screen.getByRole('button', { name: 'More: Price' });
    await userEvent.click(more);
    await userEvent.click(more);
    await userEvent.click(more);
    expect(screen.getByLabelText('Price: 20')).toBeInTheDocument();
    expect(more).toBeDisabled();
  });
});
