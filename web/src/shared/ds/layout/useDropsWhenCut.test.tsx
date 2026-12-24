import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DinnerBlock } from '../meals/DinnerBlock';

/*
jsdom has no layout. These stand in for one, only for the column that holds
the name: its box is `box` tall, and what it holds is 100 tall, plus 50 for the
Recipe button and 30 while the name is full size. So the rule is tested (an
overflow steps up, a step gives up one whole thing, a bigger box grows it
back), not real heights: the layout guard and the shots cover those.
*/
function columnOf(element: HTMLElement) {
  return element.querySelector(':scope > h2, :scope > div > h2') ? element : null;
}

function layout(box: { height: number }) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return columnOf(this) ? box.height : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    if (!columnOf(this)) return 0;
    const hasButton = within(this, 'Recipe');
    const isNameBig = !/long/.test(this.querySelector('h2')?.className ?? '');
    return 100 + (hasButton ? 50 : 0) + (isNameBig ? 30 : 0);
  });
}

function within(column: HTMLElement, name: string) {
  return [...column.querySelectorAll('button')].some((button) => button.textContent === name);
}

// The observers the hook made, so a test can say the column changed size.
const observers: (() => void)[] = [];

function watchSizes() {
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(callback: () => void) {
        observers.push(callback);
      }
      observe = vi.fn();
      unobserve = vi.fn();
      disconnect = vi.fn();
    },
  );
}

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  observers.length = 0;
});

function tile(onRecipe = () => undefined) {
  return (
    <DinnerBlock
      title="Vegetable fried rice"
      cook={{ name: 'Jo', color: 'pink' }}
      toBuy={{ count: 1, firstName: 'Carrots' }}
      onRecipe={onRecipe}
    />
  );
}

const isNameSmall = () =>
  /long/.test(screen.getByRole('heading', { name: 'Vegetable fried rice' }).className);

describe('Dinner tonight in a tile that cannot grow', () => {
  it.each([
    { box: 200, name: 'fits', hasButton: true, isSmall: false },
    { box: 150, name: 'is a little short: the button goes', hasButton: false, isSmall: false },
    { box: 110, name: 'is shorter: the name steps down too', hasButton: false, isSmall: true },
    {
      box: 50,
      name: 'is too short for all of it: nothing more to give',
      hasButton: false,
      isSmall: true,
    },
  ])('$name (box $box)', ({ box, hasButton, isSmall }) => {
    layout({ height: box });
    renderUi(tile());
    expect(screen.queryByRole('button', { name: 'Recipe' }) !== null).toBe(hasButton);
    expect(isNameSmall()).toBe(isSmall);
  });

  it('shows everything where there is nothing to measure', () => {
    renderUi(tile());
    expect(screen.getByRole('button', { name: 'Recipe' })).toBeVisible();
    expect(isNameSmall()).toBe(false);
  });

  it('opens the recipe from the tile when the button has gone', async () => {
    layout({ height: 110 });
    const onRecipe = vi.fn();
    renderUi(tile(onRecipe));
    expect(screen.queryByRole('button', { name: 'Recipe' })).toBeNull();
    await userEvent.click(
      screen.getByRole('button', { name: 'Open the recipe for Vegetable fried rice' }),
    );
    expect(onRecipe).toHaveBeenCalledTimes(1);
  });

  it('gets the button and the name back when the box grows', () => {
    const box = { height: 110 };
    layout(box);
    watchSizes();
    renderUi(tile());
    expect(screen.queryByRole('button', { name: 'Recipe' })).toBeNull();
    expect(isNameSmall()).toBe(true);
    box.height = 200;
    act(() => {
      for (const sized of observers) sized();
    });
    expect(screen.getByRole('button', { name: 'Recipe' })).toBeVisible();
    expect(isNameSmall()).toBe(false);
  });

  it('measures again when what the column holds changes', async () => {
    const box = { height: 150 };
    layout(box);
    function Changing() {
      const [count, setCount] = useState(1);
      return (
        <>
          <button
            type="button"
            onClick={() => {
              setCount(3);
            }}
          >
            Change
          </button>
          <DinnerBlock
            title="Vegetable fried rice"
            cook={{ name: 'Jo', color: 'pink' }}
            toBuy={{ count }}
            onRecipe={() => undefined}
          />
        </>
      );
    }
    renderUi(<Changing />);
    expect(screen.queryByRole('button', { name: 'Recipe' })).toBeNull();
    box.height = 200;
    await userEvent.click(screen.getByRole('button', { name: 'Change' }));
    expect(screen.getByRole('button', { name: 'Recipe' })).toBeVisible();
  });
});
