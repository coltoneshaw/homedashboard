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

describe('PinPad', () => {
  it('reports the PIN after the last digit and never shows it', async () => {
    const onComplete = vi.fn();
    renderUi(<PinPad onComplete={onComplete} />);
    for (const digit of ['1', '9', '0']) {
      await userEvent.click(screen.getByRole('button', { name: digit }));
    }
    expect(screen.getByRole('status')).toHaveTextContent('3 of 4 digits typed');
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }));
    await userEvent.click(screen.getByRole('button', { name: '2' }));
    await userEvent.click(screen.getByRole('button', { name: '7' }));
    expect(onComplete).toHaveBeenCalledWith('1927');
    expect(screen.getByRole('status')).toHaveTextContent('0 of 4 digits typed');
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
