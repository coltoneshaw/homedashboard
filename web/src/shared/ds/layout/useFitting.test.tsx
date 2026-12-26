import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DinnerBlock } from '../meals/DinnerBlock';
import { GroceryList } from '../meals/GroceryList';
import { StockList } from '../meals/StockList';

/*
jsdom has no layout. These stand in for one: every box is `box` tall, and
the nth child of a box is 40 tall and sits under the ones before it.
*/
const row = 40;

function layout(box: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    const bottom = place < 0 ? box : (place + 1) * row;
    return { top: 0, bottom, height: row } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('a list in a tile that cannot grow', () => {
  it('GroceryList says how many are left and leads to the list', async () => {
    layout(80);
    const onOpen = vi.fn();
    const items = ['Milk', 'Eggs', 'Rice', 'Beans'].map((name) => ({
      id: name,
      name,
      isGot: false,
    }));
    renderUi(<GroceryList items={items} onToggle={() => undefined} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole('button', { name: /^show all 4 groceries$/i }));
    expect(onOpen).toHaveBeenCalled();
  });

  // The Meals screen's own lists scroll in their tile and hide nothing.
  it.each([
    { name: 'GroceryList', isScrolling: true, rows: 4, more: false },
    { name: 'GroceryList', isScrolling: false, rows: 2, more: true },
    { name: 'StockList', isScrolling: true, rows: 4, more: false },
    { name: 'StockList', isScrolling: false, rows: 1, more: true },
  ])(
    '$name scrolling $isScrolling: $rows rows, line $more',
    ({ name, isScrolling, rows, more }) => {
      layout(80);
      const names = ['Milk', 'Eggs', 'Rice', 'Beans'];
      renderUi(
        name === 'GroceryList' ? (
          <GroceryList
            items={names.map((item) => ({ id: item, name: item, isGot: false }))}
            onToggle={() => undefined}
            isScrolling={isScrolling}
          />
        ) : (
          <StockList
            items={names.map((item) => ({ id: item, name: item, count: 1 }))}
            isScrolling={isScrolling}
          />
        ),
      );
      expect(names.filter((item) => screen.queryByText(item) !== null)).toHaveLength(rows);
      expect(screen.queryByText(/more$/) !== null).toBe(more);
    },
  );
});

describe('a list in a tile on a board drawn at a scale', () => {
  // Layout says 80 tall; the board is drawn at a scale, so rows and box are measured in drawn pixels.
  it.each([{ scale: 1 }, { scale: 1.05 }, { scale: 0.8 }])(
    'at $scale the same two rows show',
    ({ scale }) => {
      vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(80);
      vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(80);
      vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
        this: HTMLElement,
      ) {
        // The list is the one box with the rows inside it.
        if (this.childElementCount > 1)
          return { top: 0, bottom: 80 * scale, height: 80 * scale } as DOMRect;
        const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : 0;
        return { top: 0, bottom: (place + 1) * row * scale, height: row * scale } as DOMRect;
      });
      const names = ['Milk', 'Eggs', 'Rice', 'Beans'];
      renderUi(
        <GroceryList
          items={names.map((item) => ({ id: item, name: item, isGot: false }))}
          onToggle={() => undefined}
        />,
      );
      expect(names.filter((item) => screen.queryByText(item) !== null)).toHaveLength(2);
    },
  );
});

describe('Dinner tonight in a short tile', () => {
  // Extras are 40 tall each: the sides, then the facts. None is cut.
  it.each([
    { box: 0, sides: true, facts: true },
    { box: 100, sides: true, facts: true },
    { box: 60, sides: true, facts: false },
    { box: 20, sides: false, facts: false },
  ])('with $box of room: sides $sides, facts $facts, Recipe always', ({ box, sides, facts }) => {
    layout(box);
    renderUi(
      <DinnerBlock
        title="Fajitas"
        sides={['Rice']}
        facts={['30 minutes']}
        onRecipe={() => undefined}
      />,
    );
    expect(screen.getByRole('button', { name: 'Recipe' })).toBeVisible();
    expect(screen.queryByText('with Rice') !== null).toBe(sides);
    expect(screen.queryByText('30 minutes') !== null).toBe(facts);
  });
});
