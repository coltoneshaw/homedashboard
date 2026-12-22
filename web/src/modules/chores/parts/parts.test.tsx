import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { choreItem } from '@/test/wireFixtures';
import { renderUi } from '@/test/renderUi';
import { GrabRow } from './GrabRow';
import { JobRow } from './JobRow';
import { ordinal } from './ordinal';
import { PlaceBadge } from './PlaceBadge';

describe('ordinal', () => {
  it.each([
    [1, '1st'],
    [2, '2nd'],
    [3, '3rd'],
    [4, '4th'],
    [11, '11th'],
    [12, '12th'],
    [13, '13th'],
    [21, '21st'],
    [22, '22nd'],
    [111, '111th'],
  ])('%i is %s', (place, words) => {
    expect(ordinal(place)).toBe(words);
  });
});

describe('PlaceBadge', () => {
  it.each([
    [{ place: 1, stars: 9 }, '1st · 9 ★'],
    [{ place: 3, stars: 2 }, '3rd · 2 ★'],
    [{ stars: 0 }, '0 ★'],
  ])('%j reads %s', (given, words) => {
    renderUi(<PlaceBadge {...given} />);
    expect(screen.getByText(words)).toBeVisible();
  });

  it('draws nothing when the stars are not sent', () => {
    const { container } = renderUi(<PlaceBadge place={1} />);
    expect(container).not.toHaveTextContent('★');
  });
});

describe('JobRow', () => {
  it('ticks, shows its stars and its week', async () => {
    const onTick = vi.fn();
    renderUi(
      <JobRow
        job={choreItem({ stars: 2, weekDone: [true, true, false, false, false, false, false] })}
        onTick={onTick}
      />,
    );
    expect(screen.getByText('2 ★')).toBeVisible();
    expect(screen.getByRole('img', { name: '2 of 7 days done' })).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: /Feed the cat/ }));
    expect(onTick).toHaveBeenCalledWith(true);
  });

  it.each([
    [{ due: 'late' as const }, true],
    [{ due: 'late' as const, isDone: true }, false],
    [{ due: 'today' as const }, false],
  ])('%j late is %s', (given, isLate) => {
    renderUi(<JobRow job={choreItem(given)} onTick={vi.fn()} />);
    expect(screen.queryByText('Late') !== null).toBe(isLate);
  });
});

describe('GrabRow', () => {
  it('offers "I\'ll do it" and says so when tapped', async () => {
    const onTake = vi.fn();
    renderUi(<GrabRow job={choreItem()} onTake={onTake} />);
    await userEvent.click(screen.getByRole('button', { name: "I'll do it" }));
    expect(onTake).toHaveBeenCalledOnce();
  });

  it('has no button once the job is done', () => {
    renderUi(<GrabRow job={choreItem({ isDone: true })} onTake={vi.fn()} />);
    expect(screen.queryByRole('button', { name: "I'll do it" })).toBeNull();
  });
});
