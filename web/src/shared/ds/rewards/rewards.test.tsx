import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Notice } from '../layout/Notice';
import { PageBar } from '../layout/PageBar';
import { PinPad } from '../people/PinPad';
import { RewardTile } from './RewardTile';
import { SpinWheel } from './SpinWheel';
import { StarBank } from './StarBank';

describe('RewardTile', () => {
  it('can be bought with enough stars', async () => {
    const onRedeem = vi.fn();
    renderUi(<RewardTile title="Movie night" cost={8} starsToGo={0} onRedeem={onRedeem} />);
    await userEvent.click(screen.getByRole('button', { name: 'Get it' }));
    expect(onRedeem).toHaveBeenCalled();
  });

  it('says how many more stars are needed', () => {
    renderUi(<RewardTile title="Movie night" cost={8} starsToGo={3} onRedeem={vi.fn()} />);
    expect(screen.getByText('3 more stars to go')).toBeVisible();
    expect(screen.queryByRole('button')).toBeNull();
  });
});

describe('RewardTile, full and compact', () => {
  it.each([
    { name: 'full', isCompact: false, lines: true },
    { name: 'compact', isCompact: true, lines: false },
  ])('$name draws the detail and last-got lines: $lines', ({ isCompact, lines }) => {
    renderUi(
      <RewardTile
        title="Movie night"
        detail="Friday family movie night"
        lastGot="Last got Friday, Jo chose"
        cost={8}
        starsToGo={3}
        isCompact={isCompact}
        onRedeem={vi.fn()}
      />,
    );
    expect(screen.getByText('Movie night')).toBeVisible();
    expect(screen.getByText('8 ★')).toBeVisible();
    expect(screen.getByText('3 more stars to go')).toBeVisible();
    expect(screen.queryByText('Friday family movie night') !== null).toBe(lines);
    expect(screen.queryByText('Last got Friday, Jo chose') !== null).toBe(lines);
  });
});

describe('StarBank', () => {
  it('counts the stars and what is left to the reward', () => {
    renderUi(<StarBank earned={['a', 'b', 'c']} target={5} reward="a spin of the wheel" />);
    expect(screen.getByText('3')).toBeVisible();
    expect(screen.queryByRole('heading', { name: '3' })).toBeNull();
    expect(screen.getByText('2 more for a spin of the wheel')).toBeVisible();
  });
});

describe('SpinWheel', () => {
  // Three slices sit at 60, 180 and 300 degrees; the turn moves them round.
  it.each([
    { turn: 0, flipped: [true, false, false] },
    { turn: 180, flipped: [false, true, true] },
    { turn: 1080 + 60, flipped: [true, false, true] },
  ])('turns the labels on the right half round, at a turn of $turn', ({ turn, flipped }) => {
    renderUi(
      <SpinWheel prizes={['Pick the movie', 'Ice cream trip', 'Stay up late']} turn={turn} />,
    );
    const seen = ['Pick the movie', 'Ice cream trip', 'Stay up late'].map((prize) =>
      Object.hasOwn(screen.getByText(prize).dataset, 'flipped'),
    );
    expect(seen).toEqual(flipped);
  });

  it('spins when asked', async () => {
    const onSpin = vi.fn();
    renderUi(<SpinWheel prizes={['Ice cream', 'Park']} turn={0} onSpin={onSpin} />);
    await userEvent.click(screen.getByRole('button', { name: 'Spin the wheel' }));
    expect(onSpin).toHaveBeenCalledTimes(1);
  });

  it('cannot be spun again while it is spinning', () => {
    renderUi(<SpinWheel prizes={['Ice cream', 'Park']} turn={720} onSpin={vi.fn()} isSpinning />);
    expect(screen.getByRole('button', { name: 'Spin the wheel' })).toBeDisabled();
  });
});

const key = (name: string) => screen.getByRole('button', { name });

const tap = async (pin: string) => {
  for (const digit of pin) await userEvent.click(key(digit));
};

describe('PinPad', () => {
  it('draws a dot for each digit typed and nothing before the first', async () => {
    renderUi(<PinPad onComplete={vi.fn()} />);
    expect(screen.queryAllByTestId('pin-dot')).toHaveLength(0);
    expect(screen.getByRole('status')).toHaveTextContent('0 digits typed');
    expect(key('OK')).toBeDisabled();
    await tap('1');
    expect(screen.getByRole('status')).toHaveTextContent('1 digit typed');
    expect(key('OK')).toBeEnabled();
    await tap('90');
    expect(screen.getAllByTestId('pin-dot')).toHaveLength(3);
    expect(screen.getByRole('status')).toHaveTextContent('3 digits typed');
    await userEvent.click(key('Delete'));
    expect(screen.getAllByTestId('pin-dot')).toHaveLength(2);
  });

  it.each([
    { what: 'one digit', pin: '1' },
    { what: 'a short one', pin: '190' },
    { what: 'four digits', pin: '1927' },
    { what: 'five digits', pin: '19275' },
    { what: 'six digits', pin: '192750' },
    { what: 'seven digits', pin: '1927503' },
  ])('sends $what on OK, not before', async ({ pin }) => {
    const onComplete = vi.fn();
    renderUi(<PinPad onComplete={onComplete} />);
    await tap(pin);
    expect(onComplete).not.toHaveBeenCalled();
    await userEvent.click(key('OK'));
    expect(onComplete.mock.calls).toEqual([[pin]]);
    expect(screen.getByRole('status')).toHaveTextContent('0 digits typed');
  });

  it('sends by itself at the eighth digit', async () => {
    const onComplete = vi.fn();
    renderUi(<PinPad onComplete={onComplete} />);
    await tap('19275036');
    expect(onComplete.mock.calls).toEqual([['19275036']]);
    expect(key('OK')).toBeDisabled();
  });

  it.each([
    { what: 'typed on the keyboard', tapped: '', keys: '1927{Enter}', sent: [['1927']] },
    { what: 'with the last key still in focus', tapped: '1927', keys: '{Enter}', sent: [['1927']] },
    { what: 'after Backspace', tapped: '', keys: '1928{Backspace}7{Enter}', sent: [['1927']] },
    { what: 'with nothing typed', tapped: '', keys: '{Enter}', sent: [] },
  ])('sends once on Enter: $what', async ({ tapped, keys, sent }) => {
    const onComplete = vi.fn();
    renderUi(<PinPad onComplete={onComplete} />);
    await tap(tapped);
    await userEvent.keyboard(keys);
    expect(onComplete.mock.calls).toEqual(sent);
  });

  it('leaves the keys of a field beside it alone', async () => {
    const onComplete = vi.fn();
    renderUi(
      <>
        <input aria-label="Name" />
        <PinPad onComplete={onComplete} />
      </>,
    );
    await userEvent.type(screen.getByRole('textbox', { name: 'Name' }), '1927{Enter}');
    expect(onComplete).not.toHaveBeenCalled();
    expect(screen.getByRole('status')).toHaveTextContent('0 digits typed');
  });

  it('takes nothing while a try is being checked', async () => {
    const onComplete = vi.fn();
    renderUi(<PinPad onComplete={onComplete} isBusy />);
    await userEvent.keyboard('1927{Enter}');
    expect(key('1')).toBeDisabled();
    expect(key('OK')).toBeDisabled();
    expect(onComplete).not.toHaveBeenCalled();
  });
});

describe('PageBar and Notice', () => {
  it('goes back', async () => {
    const onBack = vi.fn();
    renderUi(<PageBar title="Goals" onBack={onBack} />);
    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(onBack).toHaveBeenCalled();
  });

  it('announces an error', () => {
    renderUi(
      <Notice kind="error" title="Could not load the calendar" detail="Try again in a minute." />,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('Could not load the calendar');
  });
});
