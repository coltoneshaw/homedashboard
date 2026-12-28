import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DinnerBlock } from './DinnerBlock';

describe('DinnerBlock as one target', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each([
    {
      name: 'a planned dinner opens its recipe',
      props: { title: 'Chicken fajitas' },
      target: 'Open the recipe for Chicken fajitas',
      inner: 'Recipe',
      handler: 'onRecipe' as const,
    },
    {
      name: 'an empty night asks to pick one',
      props: {},
      target: 'Pick a dinner for tonight',
      inner: 'Pick a dinner',
      handler: 'onPlan' as const,
    },
  ])(
    '$name: the tile and its own button each do it once',
    async ({ props, target, inner, handler }) => {
      const act = vi.fn();
      renderUi(<DinnerBlock {...props} {...{ [handler]: act }} />);
      await userEvent.click(screen.getByRole('button', { name: target }));
      expect(act).toHaveBeenCalledTimes(1);
      await userEvent.click(screen.getByRole('button', { name: inner }));
      expect(act).toHaveBeenCalledTimes(2);
    },
  );

  // Dinner tonight was over at 1024x600 and 1024x768: the marks row wraps, and the
  // button, the name's size and the gaps were already given up. Last the buy mark goes.
  it.each([
    { name: 'a block that fits keeps the buy mark', isCut: false, hasBuy: true, hasButton: true },
    { name: 'a block cut to the last step drops it', isCut: true, hasBuy: false, hasButton: false },
  ])('$name', ({ isCut, hasBuy, hasButton }) => {
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(isCut ? 10 : 0);
    renderUi(
      <DinnerBlock
        title="Pasta"
        toBuy={{ count: 1, firstName: 'Carrots' }}
        onRecipe={() => undefined}
      />,
    );
    expect(screen.getByRole('heading', { name: 'Pasta' })).toBeInTheDocument();
    expect(screen.queryByText('Buy Carrots') !== null).toBe(hasBuy);
    expect(screen.queryByRole('button', { name: 'Recipe' }) !== null).toBe(hasButton);
    // The corner still counts what is left to buy.
    expect(screen.getByText('1 to buy')).toBeInTheDocument();
  });

  it('is reached from the keyboard: the tile first, then Recipe', async () => {
    const act = vi.fn();
    renderUi(<DinnerBlock title="Chicken fajitas" onRecipe={act} />);
    await userEvent.tab();
    expect(
      screen.getByRole('button', { name: 'Open the recipe for Chicken fajitas' }),
    ).toHaveFocus();
    await userEvent.keyboard('{Enter}');
    expect(act).toHaveBeenCalledTimes(1);
    await userEvent.tab();
    expect(screen.getByRole('button', { name: 'Recipe' })).toHaveFocus();
  });

  it('is not a target when it has nothing to do', () => {
    renderUi(<DinnerBlock title="Chicken fajitas" />);
    expect(screen.queryByRole('button')).toBeNull();
  });
});

describe('DinnerBlock with a long name', () => {
  it('keeps the whole name, the heading and the Recipe button', () => {
    const title = 'Slow roasted sheet pan chicken with pepp';
    renderUi(<DinnerBlock title={title} onRecipe={vi.fn()} />);
    expect(screen.getByRole('heading', { name: title })).toBeVisible();
    expect(screen.getByText('Dinner tonight')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Recipe' })).toBeVisible();
  });

  it('clamps to two lines (three on a phone) with an ellipsis, and steps down a size when long', () => {
    renderUi(<DinnerBlock title="Slow roasted sheet pan chicken with peppers and rice" />);
    const heading = screen.getByRole('heading', {
      name: 'Slow roasted sheet pan chicken with peppers and rice',
    });
    expect(heading).toHaveAttribute('data-line-clamp', 'true');
    expect(heading.style.getPropertyValue('--title-line-clamp')).toBe('2');
    expect(heading.className).toMatch(/long/);
  });
});
