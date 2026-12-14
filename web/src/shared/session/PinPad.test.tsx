import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { PinPad } from './PinPad';

async function tap(...keys: string[]) {
  for (const key of keys) await userEvent.click(screen.getByRole('button', { name: key }));
}

describe('PinPad', () => {
  it('has ten digit keys and takes no focus by itself', () => {
    renderUi(<PinPad title="Colton, enter your PIN" onSubmit={vi.fn()} onCancel={vi.fn()} />);
    expect(screen.getByText('Colton, enter your PIN')).toBeInTheDocument();
    for (const digit of ['0', '1', '2', '3', '4', '5', '6', '7', '8', '9']) {
      expect(screen.getByRole('button', { name: digit })).toBeEnabled();
    }
    expect(document.body).toHaveFocus();
  });

  it('counts the digits without showing them, and unlocks from four', async () => {
    const onSubmit = vi.fn();
    renderUi(<PinPad title="Enter your PIN" onSubmit={onSubmit} onCancel={vi.fn()} />);
    const unlock = screen.getByRole('button', { name: 'Unlock' });
    expect(screen.getByRole('status')).toHaveTextContent('0 digits entered');
    expect(unlock).toBeDisabled();

    await tap('1');
    expect(screen.getByRole('status')).toHaveTextContent('1 digit entered');
    await tap('2', '3');
    expect(unlock).toBeDisabled();
    await tap('4');
    expect(screen.getByRole('status')).toHaveTextContent('4 digits entered');
    expect(screen.getByRole('status')).not.toHaveTextContent('1234');

    await userEvent.click(unlock);
    expect(onSubmit).toHaveBeenCalledWith('1234');
    // Cleared, ready for another try.
    expect(screen.getByRole('status')).toHaveTextContent('0 digits entered');
  });

  it('takes back the last digit with Undo', async () => {
    const onSubmit = vi.fn();
    renderUi(<PinPad title="Enter your PIN" onSubmit={onSubmit} onCancel={vi.fn()} />);
    await tap('1', '2', '9', 'Undo', '3', '4', 'Unlock');
    expect(onSubmit).toHaveBeenCalledWith('1234');
  });

  it('stops at eight digits', async () => {
    const onSubmit = vi.fn();
    renderUi(<PinPad title="Enter your PIN" onSubmit={onSubmit} onCancel={vi.fn()} />);
    await tap('1', '2', '3', '4', '5', '6', '7', '8', '9', '0', 'Unlock');
    expect(onSubmit).toHaveBeenCalledWith('12345678');
  });

  it('can be typed on a keyboard that is there', async () => {
    const onSubmit = vi.fn();
    renderUi(<PinPad title="Enter your PIN" onSubmit={onSubmit} onCancel={vi.fn()} />);
    await userEvent.keyboard('12x9{Backspace}34{Enter}');
    expect(onSubmit).toHaveBeenCalledWith('1234');
  });

  it("shows the server's sentence after a wrong PIN", () => {
    renderUi(
      <PinPad
        title="Enter your PIN"
        error="Wrong PIN. 4 tries left."
        onSubmit={vi.fn()}
        onCancel={vi.fn()}
      />,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('Wrong PIN. 4 tries left.');
    expect(screen.getByRole('button', { name: '1' })).toBeEnabled();
  });

  it('shows the lockout sentence and stops taking digits', async () => {
    const onSubmit = vi.fn();
    renderUi(
      <PinPad
        title="Enter your PIN"
        error="Too many tries. Try again in 5 minutes."
        locked
        onSubmit={onSubmit}
        onCancel={vi.fn()}
      />,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('Too many tries. Try again in 5 minutes.');
    expect(screen.getByRole('button', { name: '1' })).toBeDisabled();
    await userEvent.keyboard('1234{Enter}');
    expect(screen.getByRole('status')).toHaveTextContent('0 digits entered');
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('waits while a PIN is being checked', () => {
    renderUi(<PinPad title="Enter your PIN" busy onSubmit={vi.fn()} onCancel={vi.fn()} />);
    expect(screen.getByRole('button', { name: '5' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Unlock' })).toBeDisabled();
  });

  it('can be left with Not now', async () => {
    const onCancel = vi.fn();
    renderUi(<PinPad title="Enter your PIN" onSubmit={vi.fn()} onCancel={onCancel} />, {
      theme: 'admin',
    });
    await userEvent.click(screen.getByRole('button', { name: 'Not now' }));
    expect(onCancel).toHaveBeenCalledTimes(1);
  });
});
