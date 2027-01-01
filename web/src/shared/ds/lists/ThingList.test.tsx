import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ThingList } from './ThingList';
import type { ThingItem, ThingListWords } from './ThingList';

const words: ThingListWords = {
  label: 'Household',
  noun: 'things',
  left: (count) => `${count} to get`,
  none: 'All done',
  countLabel: 'things to get',
};

const items: ThingItem[] = [
  { id: '1', name: 'Paper towels', detail: '2 packs', tag: 'Costco', isDone: false },
  { id: '2', name: 'Dish soap', whose: 'Jo', isDone: false },
  { id: '3', name: 'Light bulbs', isDone: true, canRemove: true },
];

describe('ThingList', () => {
  it.each([
    { name: 'a tile', isBare: false, heading: true },
    { name: 'a pop-out', isBare: true, heading: false },
  ])('draws every row as $name', ({ isBare, heading }) => {
    renderUi(
      <ThingList
        words={words}
        items={items}
        onToggle={() => undefined}
        isBare={isBare}
        isGrowing
      />,
    );
    expect(screen.getByText('Paper towels')).toBeInTheDocument();
    expect(screen.getByText('2 packs')).toBeInTheDocument();
    expect(screen.getByText('Costco')).toBeInTheDocument();
    expect(screen.getByText('Jo')).toBeInTheDocument();
    expect(screen.queryByText('Household') !== null).toBe(heading);
    expect(screen.queryByText('2 to get') !== null).toBe(heading);
  });

  it.each([
    { name: 'some left', done: [false, true], hint: '1 to get' },
    { name: 'none left', done: [true, true], hint: 'All done' },
  ])('says what is left: $name', ({ done, hint }) => {
    const rows = done.map((isDone, index) => ({
      id: String(index),
      name: `Thing ${index}`,
      isDone,
    }));
    renderUi(<ThingList words={words} items={rows} onToggle={() => undefined} isGrowing />);
    expect(screen.getByText(hint)).toBeInTheDocument();
  });

  it.each([
    { name: 'a tile', isBare: false },
    { name: 'a pop-out', isBare: true },
  ])('shows each price and the total on $name', ({ isBare }) => {
    const priced: ThingItem[] = [
      { id: '1', name: 'Tent', price: '$120.00', isDone: false },
      { id: '2', name: 'Lantern', price: '$24.50', isDone: false },
      { id: '3', name: 'Matches', isDone: false },
    ];
    renderUi(
      <ThingList
        words={words}
        items={priced}
        total="$144.50"
        onToggle={() => undefined}
        isBare={isBare}
        isGrowing
      />,
    );
    expect(screen.getByText('$120.00')).toBeInTheDocument();
    expect(screen.getByText('$24.50')).toBeInTheDocument();
    expect(screen.getByText('Total')).toBeInTheDocument();
    expect(screen.getByText('$144.50')).toBeInTheDocument();
  });

  it('has no total line without a total', () => {
    renderUi(<ThingList words={words} items={items} onToggle={() => undefined} isGrowing />);
    expect(screen.queryByText('Total')).not.toBeInTheDocument();
  });

  it('ticks a row and takes one off', async () => {
    const onToggle = vi.fn();
    const onRemove = vi.fn();
    renderUi(
      <ThingList words={words} items={items} onToggle={onToggle} onRemove={onRemove} isGrowing />,
    );
    await userEvent.click(screen.getByRole('checkbox', { name: /paper towels/i }));
    expect(onToggle).toHaveBeenCalledWith('1', true);
    await userEvent.click(screen.getByRole('button', { name: 'Remove Light bulbs' }));
    expect(onRemove).toHaveBeenCalledWith('3');
    expect(screen.queryByRole('button', { name: 'Remove Dish soap' })).toBeNull();
  });
});
